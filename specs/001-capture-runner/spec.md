# Feature Specification: ffmpeg-capture-runner

**Status:** v0.4 (accepted for implementation).
**Repo:** `senlite/ffmpeg-capture-runner`, a standalone public repo. The binary is `ffcr`.
**Licences:** the tool is **MIT**. The FFmpeg binary it drives is **GPL** and is a **separate program** with its own licence text, version, configure flags and source link. The tool never links FFmpeg.

---

## Spec summary

1. **What it is:** a small, generic MIT-licensed command-line tool (one static Go binary) that records video and grabs stills by **running the `ffmpeg` executable**. It never links FFmpeg's libraries (`libav*`).
2. **How apps call it (v1):** **command-line arguments** or a **JSON-lines pipe** (stdin/stdout) **only**. There's no network listener. Local HTTP is deferred to v1.1, and only if an app needs it. Nothing domain-specific goes into the tool.
3. **Requests:** `record`, `still` (from a file at a timestamp, from a live source, or **during an active recording**), `stop`, `status`, `probe`, `devices`, `recover`, `health` and `version`.
4. **Recording format:** recordings always go to **MKV**, which survives crashes and power cuts. On a clean stop the tool **remuxes to MP4** (stream copy, no re-encode) and verifies the MP4 (duration and streams) before deleting the MKV. Keeping it is optional through `keep_source`, which apps can override and which defaults to false.
5. **Still during recording:** the same FFmpeg process splits the video into a low-rate raw frame feed that the tool keeps in memory. A still is saved with **no gap in the recording**, with a target of **p95 ≤ 500 ms** from request to finished file.
6. **Licensing:** the tool is MIT. FFmpeg is a separate, pinned GPL build (**BtbN**, ready-made, for the initial releases) with `COPYING.GPL`, its exact version, configure flags and a **mirrored source archive** in `NOTICE` and the installer.
7. **Graceful degradation:** the app finds the tool with `health --json` (a versioned protocol). If the tool is missing or incompatible, the app keeps running with reduced recording.
8. **Safety:** no shell, argv arrays only, allowlisted options, validated paths and devices. No raw FFmpeg arguments come from callers.
9. **Robustness:**
   - **Stopping:** `q`, then a signal, then a kill, with no orphan processes.
   - **Device unplugged:** the MKV stays usable and the tool returns a structured error.
   - **Low disk space** (all thresholds configurable):
     - a recording needs 10 GiB free to start;
     - it stops cleanly at 2 GiB free;
     - the conversion to MP4 runs only if there's free space at least the size of the MKV. Otherwise the MKV is kept for `recover`.
   - **Device lost:** 5 s with no frames, configurable. Black or no-signal frames that keep arriving do **not** count as a lost device.
   - **Same device twice:** a second recording on a device that's already recording is refused.
10. **Errors and logs:** structured JSON errors with stable codes and documented exit codes. Logs carry metadata only, never frames or file content.
11. **Platforms:** Windows first (DirectShow inputs, since Windows is the primary target), then Linux (v4l2).
12. **Tests:** strict TDD, with each failing test committed first. No hardware is needed: tests use FFmpeg `lavfi` sources plus a **fake-ffmpeg stub**. A **60-minute soak test** runs on Windows. Fixtures are synthetic only, with no real-world recordings.
13. **CI and releases:** a GitHub Actions matrix (Windows and Ubuntu). Releases bundle the pinned FFmpeg with SHA-256 checksums.
14. **Out of scope / later:** HTTP mode (v1.1), H.264 patent licensing (open with any build), hardware-encoder selection, our own FFmpeg CI build, and code-signing.
15. **Acceptance:** AC-1 to AC-19 (§8). Every item maps to an automated test or a release-checklist item.

---

## 0. Decision record

| # | Decision | Status |
|---|---|---|
| D1 | The language is **Go** (single static binary, no cgo) | Decided |
| D2 | The wrapper is **MIT**. **FFmpeg is a separate GPL** file, never linked | Decided |
| D3 | The initial releases use a **pinned ready-made BtbN GPL build** (win64 and linux64), with its **source archive mirrored** as a release asset on this repo. **Our own CI build of FFmpeg comes later** | Decided |
| D4 | v1 interfaces are **CLI and the JSON-lines pipe only**. HTTP is **v1.1, only if an app needs it** | Scope decision (v1) |
| D5 | **Still during recording is in v1** | Scope decision (v1) |
| D6 | The default recording container is **MKV**. A clean stop gives a remux (no re-encode) to MP4. The MKV is kept until the MP4 is verified, then deleted unless `keep_source` (app-overridable, default **false**) | Scope decision (v1) |
| D8 | Disk thresholds (configurable): **≥ 10 GiB free to start**, **stop cleanly at 2 GiB**, **free space ≥ MKV size before the remux** (else keep the MKV, return `E_DISK_LOW`, leave it for `recover`) | Decided |
| D9 | Device lost after **5 s with no frames** (configurable). Black or no-signal frames that keep arriving are **not** device loss | Decided |
| D7 | Repo name and org: `ffmpeg-capture-runner` under the Senlite org (binary `ffcr`) | Decided |

## 1. Problem and goal

Applications that need H.264 recording and still capture usually want x264, which is GPL. Linking it into an application would put that application under the GPL. This project keeps FFmpeg and x264 in a **separate executable**. Applications drive it only across a **process boundary**, through a small, generic, open-source wrapper with a stable protocol.

**Goal:** a reusable, minimal, well-tested tool that any application can use to record from a capture source or file, and to grab still images (including during a recording), without linking FFmpeg.

**Non-goals:** a video editor, a streaming server, a general FFmpeg front-end that passes arbitrary arguments through, any domain-specific logic, any GUI, and any network interface in v1.

## 2. Users and scenarios

| # | Scenario | Example request |
|---|---|---|
| S1 | Record from a capture device at a quality preset | "record `video=USB Capture HDMI` to `C:\out\a.mp4` at `high`" |
| S2 | Stop a recording gracefully and get a verified MP4 | `stop` on the pipe, or Ctrl+C or SIGTERM on the CLI |
| S3 | Record for a fixed duration | "record … for 30s" |
| S4 | Grab a still from a file at a timestamp | "grab a still at 00:12 from `in.mp4` to `s.png`" |
| S5 | Grab a still from a live device while not recording | "still from `video=…` to `s.jpg`" |
| S6 | **Grab a still from a live recording without interrupting it** | `still {session_id, output}` |
| S7 | Discover devices | `devices --json` |
| S8 | App discovers the tool and its capabilities | `health --json` and `version --json` |
| S9 | Tool or FFmpeg missing or broken | The app gets a clean "unavailable" result and degrades |
| S10 | Power cut or crash mid-recording, then recover | The MKV survives, and `recover --input x.mkv` produces an MP4 |
| S11 | Device unplugged, or disk nearly full | The recording ends cleanly with a usable file and a structured error |

## 3. Hard requirements

### R1: Generic
- **R1.1** The tool accepts plain, domain-neutral requests: `record`, `still`, `stop`, `status`, `probe`, `devices`, `recover`, `health` and `version`.
- **R1.2** No domain-specific terms, logic or defaults appear in the code, docs, tests or fixtures. The tool stays a general video-capture runner. CI enforces this with a case-insensitive banned-words grep (`scripts/banned-words.sh`, §7).
- **R1.3** Quality is expressed as presets (`low`, `medium`, `high`, `lossless-ish`) plus optional bounded overrides (`crf`, `fps`, `size`). Callers never pass FFmpeg arguments directly.

### R2: Process boundary only
- **R2.1** In v1, callers talk to the tool **only** through:
  (a) CLI arguments plus exit code and stdout JSON;
  (b) a **JSON-lines pipe** (`serve --stdio`), with one JSON object per line in each direction.

  **v1 opens no network sockets.** A loopback HTTP mode is deferred to v1.1, and will only be added if a calling app needs it (§9).
- **R2.2** The tool shares **no code, libraries, headers or generated clients** with any caller. No application code goes into the repo. Callers implement the protocol from the published docs and JSON Schema.
- **R2.3** The tool **only spawns the `ffmpeg` and `ffprobe` executables**. It never links or loads `libav*`, `libsw*`, `libx264` or any other FFmpeg library, and never uses cgo. CI enforces this.
- **R2.4** The protocol is versioned (`protocol: "1"`). Additive changes keep the version. Breaking changes bump it, and `health` reports every supported version.

### R3: Shipped as its own component
- **R3.1** The tool is its own installable component, with its own directory, version, licence and checksum. It is never merged into the caller's executable.
- **R3.2** **Licensing:**
  - The wrapper source is **MIT** (`LICENSE`). It never links FFmpeg, so MIT is compatible.
  - The bundled **FFmpeg binary is GPL** (the pinned BtbN GPL build with x264; its exact GPL version is recorded in the release). It ships as **separate files** (`ffmpeg/ffmpeg(.exe)` and `ffprobe(.exe)`) with:
    - `ffmpeg/COPYING.GPL`;
    - `ffmpeg/BUILDINFO.txt` (exact version, `-version` and `-buildconf` output, configure flags, x264 version, build source and date);
    - the **corresponding source** archives for FFmpeg, x264 and the other GPL components, **mirrored as release assets** on our repo and linked from `NOTICE`.
  - `NOTICE` at the root of the release lists every component, its licence and its source link.
  - The installer for any app that bundles this component must show or include `NOTICE` and `ffmpeg/COPYING.GPL` (documented in `docs/integrating.md`).
- **R3.3** **Graceful absence:** using the discovery and health contract (§5.7), a caller can tell **available**, **degraded** and **unavailable** apart in under 2 s, with no side effects.

## 4. Functional requirements

### 4.1 Commands (CLI form; the pipe uses the same request objects)

```
ffcr version [--json]
ffcr health  [--json] [--ffmpeg PATH]
ffcr devices [--json]
ffcr probe   --input SRC [--json]
ffcr record  --input SRC --output FILE.mp4|FILE.mkv [--preset P] [--duration D] [--overwrite]
             [--crf N] [--fps N] [--size WxH] [--audio SRC|none]
             [--keep-source] [--min-free-start SIZE] [--min-free-stop SIZE]
             [--no-frames-timeout DUR] [--still-fps N] [--json]
ffcr still   --input SRC --output FILE [--at HH:MM:SS(.mmm)] [--format png|jpg] [--json]
ffcr recover --input FILE.mkv --output FILE.mp4 [--json]
ffcr serve   --stdio
```
`ffcr` is the binary name. A still *during a recording* is only available in `serve --stdio`, because it needs the live session (§5.4).

- **FR-1 Input sources** are typed and validated:
  - `file:<path>`;
  - `dshow:video=<name>[:audio=<name>]` (Windows);
  - `v4l2:/dev/videoN` (Linux);
  - `lavfi:<allowlisted generator>` for `testsrc`, `testsrc2`, `smptebars`, `color` and `sine`, with bounded numeric parameters only.

  Anything else gives `E_INPUT_INVALID`.
- **FR-2 Output:**
  - The final export containers are `mp4` and `mkv`. Stills are `png` or `jpg`.
  - The parent directory must already exist.
  - The tool won't overwrite a file without `--overwrite`.
- **FR-3 Encoders:** `libx264` by default. If it's absent, the tool falls back to `mpeg4` and reports `degraded: no_x264`. Hardware encoders are out of scope for v1.
- **FR-4 Presets** map to fixed, reviewed argument sets kept in a single table, covered by golden tests.
- **FR-5 Duration** is bounded (1 s to 12 h). With no duration, recording continues until `stop` or a guard (§4.3) ends it.
- **FR-6 Still from a file at a timestamp** uses an accurate seek, takes one frame and writes the image. A timestamp beyond the end gives `E_SEEK_OUT_OF_RANGE`. A still from a live source that isn't recording takes the next frame.
- **FR-7 Devices:** on Windows, the tool parses the dshow `-list_devices` output (`ffmpeg -hide_banner -list_devices true -f dshow -i dummy`). On Linux, it enumerates `/dev/video*` and reads each name from `/sys/class/video4linux/videoN/name`. It does not use v4l2-ctl. A node whose sysfs `index` is not 0 is skipped when another node shares its device identity, which drops a metadata-only node and keeps the capture node. It returns `[{kind, name, alt_name, type}]`.
- **FR-8 Progress:** in pipe mode, `record` emits progress events (`frame`, `fps`, `time`, `size_bytes`, `drop_frames`, `dup_frames`) at most once per second.
- **FR-9 Concurrency:**
  - **One recording per device**, across all tool instances on the machine. A second request on the same device gives `E_DEVICE_BUSY` (exit 4), and the first recording is unaffected (§4.4).
  - A single instance accepts up to `--max-recordings` concurrent recordings on *different* devices (default 2). Beyond that it returns `E_BUSY` (exit 8).
  - Stills from files can run concurrently, up to a limit of 2.

### 4.2 Container policy: MKV first, then a remux to MP4 (D6)
- **FR-10 Always record to MKV.** Every recording is written to `<output-base>.rec.mkv` in the output directory, because Matroska stays readable up to its last complete cluster after a crash, kill or power cut.
- **FR-11 Clean stop:** a stop or duration end where FFmpeg exits 0 after `q`.
  - If the requested output is `.mp4`, the tool remuxes with **stream copy, with no re-encode** (`-map 0 -c copy -movflags +faststart`) to `<output>.mp4.tmp`, then **verifies** it.
  - **Verification** uses `ffprobe` and checks that:
    - the stream count and codecs match the MKV;
    - the duration is within ±0.5 s or ±0.5 %, whichever is larger;
    - the file isn't empty and is readable to the end.
  - Only after verification passes does the tool rename the `.tmp` atomically to the final name, then apply **`keep_source`** (CLI `--keep-source`, pipe field `keep_source`, and a tool config default that the app can override per request).
    - The default `false` **deletes the MKV once the MP4 is verified**.
    - `true` keeps it as `<base>.mkv`.
  - Before the remux, the free-space check in FR-18 applies.
  - If the requested output is `.mkv`, the tool just renames the recording file, with no remux.
- **FR-12 MKV is never deleted unverified.** If the remux or verification fails, the MKV is kept, the result is `status: "partial"`, `E_REMUX_FAILED` is returned with exit 5, and the MKV path is reported.
- **FR-13 Unclean end** (kill, crash, device lost, disk full, power cut): the MKV is kept as it is, and no MP4 is attempted automatically.
  - The result reports `status: "partial"`, the `mkv` path and `finalised_by`.
  - `recover --input x.mkv --output x.mp4` runs the same remux and verify step later, for example on the app's next start after a power cut.
- **FR-14 Result object:**
  `{status: "complete"|"partial"|"failed", stop_reason: "user"|"duration"|"device_lost"|"disk_low"|"disk_full"|"killed"|"shutdown", output?, mkv?, source_kept: bool, duration_s, size_bytes, finalised_by: "q"|"signal"|"kill", verified: bool}`.

### 4.3 Stop, guards and finalisation
- **FR-15 Graceful stop:**
  1. Write `q\n` to FFmpeg's stdin, then wait up to `stop_grace` (default 5 s).
  2. On Windows, send Ctrl+Break to FFmpeg's process group. On Linux, send SIGINT. Then wait 3 s.
  3. Force-kill FFmpeg.
- **FR-16** FFmpeg runs in a **Windows Job Object** (`KILL_ON_JOB_CLOSE`) or a Linux process group with `Pdeathsig`, so FFmpeg never outlives the tool.
- **FR-17 Device lost:** the tool recognises FFmpeg's device or I/O error lines (dshow and v4l2 patterns, kept in a tested table), and **no new frames** for longer than `no_frames_timeout` (CLI `--no-frames-timeout`, default **5 s**, configurable from 1 to 60 s).
  - **The detector is based only on frame arrival, never on frame content.** Black, blank or no-signal frames that keep arriving (for example, the source being withdrawn from the camera's view, or a capture card reporting no signal) are **not** device loss, and the recording continues.
  - The tool doesn't use `blackdetect` or any content heuristic to stop.
  - It then stops FFmpeg (`q`, then escalation), keeps the MKV, and returns `E_DEVICE_LOST` (exit 4) with `stop_reason: device_lost`.
  - The partial MKV must stay **playable up to the loss**.
  - If the clean-stop path succeeds, the remux to MP4 is attempted (FR-11).
- **FR-18 Disk-space guard:**
  All three thresholds are configurable in the tool's config and per request.
  - **At start:** the tool refuses if free space on the output volume is below `min_free_start` (CLI `--min-free-start`, default **10 GiB**). It returns `E_DISK_LOW` (exit 9) and FFmpeg is never spawned.
  - **During recording:** it checks every 2 s. When free space falls below `min_free_stop` (CLI `--min-free-stop`, default **2 GiB**), it does a **graceful stop** (`q`), gives `stop_reason: disk_low` and sends the event `warning: E_DISK_LOW`. The MKV is finalised and playable.
  - **Before the remux:** the tool requires free space **≥ the MKV's size**. If there isn't enough:
    - it skips the remux and keeps the MKV;
    - the result is `status: partial`, `E_DISK_LOW` (exit 9) and `detail.needed_bytes` / `detail.free_bytes`;
    - the MKV is **left for `recover`**.

    This also applies to `recover`.
  - If FFmpeg still hits ENOSPC (for example because another process filled the disk), the result is `E_DISK_FULL` (exit 9) with the MKV kept.
- **FR-19 Tool shutdown** (SIGTERM, Ctrl+C or Ctrl+Break, or stdin closing in `serve --stdio`) gracefully stops every session before the tool exits.

### 4.4 Device lock
- **FR-20** Before spawning a recording, the tool takes an **exclusive per-device lock** named by a hash of the canonical device id:
  - Windows: a named mutex `Local\ffcr-dev-<sha256>` (Local scope, since apps run in one session), or a lock file as a fallback.
  - Linux: `flock` on `$XDG_RUNTIME_DIR/ffcr/dev-<sha256>.lock`.

  The lock is released when the session ends or the process dies. A request that can't take the lock gets `E_DEVICE_BUSY` (exit 4) with `detail.held_by_session` (same instance) or `detail.held_by_pid` (another instance).

### 4.5 Errors and exit codes
- **FR-21** Every failure returns `{"ok": false, "error": {"code": "E_…", "message": "...", "detail": {...}}}`. `detail` may include up to 20 redacted lines of FFmpeg stderr.
- **FR-22 Stable exit codes:**

| Exit | Meaning | Codes |
|---|---|---|
| 0 | OK | n/a |
| 2 | Usage or validation | `E_USAGE`, `E_INPUT_INVALID`, `E_OPTION_NOT_ALLOWED`, `E_PATH_INVALID`, `E_EXISTS` |
| 3 | FFmpeg missing or unusable | `E_FFMPEG_NOT_FOUND`, `E_FFMPEG_INCOMPATIBLE` |
| 4 | Device problem | `E_DEVICE_NOT_FOUND`, `E_DEVICE_BUSY`, `E_DEVICE_LOST` |
| 5 | FFmpeg runtime or remux failure | `E_FFMPEG_FAILED`, `E_SEEK_OUT_OF_RANGE`, `E_ENCODER_UNAVAILABLE`, `E_REMUX_FAILED`, `E_STILL_FAILED` |
| 6 | Stopped, with a partial result | `E_PARTIAL` |
| 7 | Timeout or forced kill | `E_TIMEOUT` |
| 8 | Instance busy | `E_BUSY` |
| 9 | Disk space | `E_DISK_LOW`, `E_DISK_FULL` |
| 70 | Internal bug | `E_INTERNAL` |

### 4.6 Logging and privacy
- **FR-23** Logs are structured JSON on stderr, or written to a `--log-file`. Levels are `error`, `warn`, `info` and `debug`.
- **FR-24** The tool never logs or persists frame data, images, audio, thumbnails or file content.
  - The still-preview frames (§5.4) live **only in memory** and are written only to the still file the caller asked for.
  - Paths are logged as basenames by default, and as full paths only with `--log-paths`.
  - FFmpeg stderr is kept in a bounded 200-line ring buffer in memory.
- **FR-25** No telemetry, no network calls and **no listening sockets** in v1.

### 4.7 Input validation and anti-injection
- **FR-26** The tool never uses a shell. FFmpeg is started with `exec.Command(path, argv...)`, using argv arrays only.
- **FR-27** All values are validated against types and allowlists before they reach argv:
  - numbers are range-checked;
  - enums are matched exactly;
  - device names are checked against the enumerated list or a strict character class (no leading `-`, newline or NUL);
  - paths must be absolute or relative to `--root`, with no NUL, no leading `-` and no protocol prefixes (`pipe:`, `http:`, `tcp:`, `concat:`, `subfile:`, …); inputs are passed as `file:<abs>`, and outputs are checked against the extension allowlist.
- **FR-28** There is no pass-through of raw FFmpeg arguments or filters. The `lavfi` source is built only from allowlisted generators and numeric parameters.
- **FR-29** FFmpeg is resolved in this order: `--ffmpeg`, then `FFCR_FFMPEG`, then `ffmpeg/` next to the binary, then `PATH`. `health` reports the path and SHA-256. A mismatch with `ffmpeg/SHA256SUMS` gives `degraded: ffmpeg_checksum_mismatch`.

### 4.8 Platforms
- **FR-30** Windows 10/11 x64 is first-class: dshow, Unicode paths and paths with spaces, `\\?\` long paths, Job Objects and named mutexes.
- **FR-31** Linux x64 is first-class (v4l2, ALSA/Pulse), and arm64 should work. macOS is best effort.

## 5. Protocol (v1: CLI and JSON-lines pipe)

### 5.1 Envelope
Requests have the form `{"id": "<caller id>", "op": "record|still|stop|status|probe|devices|recover|health|version", "args": {...}}`.

Responses take one of three forms:
- `{"id": "...", "ok": true, "result": {...}}`;
- `{"id": "...", "ok": false, "error": {...}}`;
- events: `{"id": "...", "event": "started|progress|warning|stopping|finalised", "data": {...}}`.

The CLI prints exactly one response with `--json`. JSON Schema for every message is in `/schema/v1/*.json`.

### 5.2 Record
`args: {input, output, preset, duration_s?, overwrite?, crf?, fps?, size?, audio?, keep_source?, min_free_start_bytes?, min_free_stop_bytes?, no_frames_timeout_s?, still_fps?}`. The response is `started` with `session_id`, then `progress` events, any `warning`s, then `finalised` with the FR-14 result.

### 5.3 Still (file or live source, not recording)
`args: {input, output, at?, format?}`. The result is `{output, width, height, at_s}`.

### 5.4 Still during a recording (in v1)
`args: {session_id, output, format?: "png"|"jpg"}`.

The result is `{output, width, height, frame_pts_s, latency_ms}`, where `frame_pts_s` is the recording timestamp of the captured frame.

Requirements:
- **The recording must not be interrupted:** the FFmpeg process isn't restarted, and there's no gap or frame drop in the MKV caused by a still.
- **Latency:** p95 is ≤ **500 ms** from receiving the request to the still file being **finalised** (written, fsync'd and atomically renamed). p99 is ≤ 1 s.
- **Freshness:** the captured frame is ≤ 1 / `still_fps` + 50 ms older than the request. The default `still_fps` is 5, so a frame is at most about 250 ms old.
- **Size:** the still has the recording's resolution (pre-encode frame, not decoded from H.264).
- Up to 2 still requests can be pending per session. More than that gives `E_BUSY`.

The mechanism is in plan.md §4.5.

### 5.5 Stop, status and recover
- `stop {session_id}` returns `finalised`.
- `status` lists sessions with their device, elapsed time and free space.
- `recover {input, output}` remuxes and verifies an orphaned MKV (FR-13).

### 5.6 No HTTP in v1
HTTP mode is deferred to v1.1 (§9). `health` reports `capabilities.http: false`.

### 5.7 Discovery and health contract
`ffcr health --json` must exit within 2 s, without accessing devices or writing anything, and print:

```json
{
  "ok": true,
  "tool": {"name": "ffmpeg-capture-runner", "version": "1.0.0", "license": "MIT"},
  "protocol": {"current": "1", "supported": ["1"]},
  "status": "available | degraded | unavailable",
  "reasons": ["no_x264", "ffmpeg_checksum_mismatch", "ffmpeg_not_found"],
  "ffmpeg": {"path": "...", "version": "n7.1.x", "sha256": "...", "license": "GPL", "build": "BtbN", "encoders": ["libx264","mpeg4","png","mjpeg"], "input_formats": ["dshow","lavfi"]},
  "capabilities": {"record": true, "still": true, "still_during_record": true, "devices": true, "recover": true, "http": false}
}
```

**The caller contract** (documented in `docs/integrating.md`):
- If the binary is missing, or `health` fails to run, times out or returns `unavailable`, recording is unavailable and the caller keeps running with reduced recording.
- If the protocol isn't supported, treat the tool as unavailable.
- If the status is `degraded`, use the capabilities and reasons to decide.
- On start, callers should scan for orphaned `*.rec.mkv` files and offer `recover`.

`version --json` returns only the tool and protocol versions and doesn't spawn FFmpeg.

## 6. Non-functional requirements
- **NFR-1** A single static binary under 15 MB, excluding FFmpeg.
- **NFR-2** `version` runs in under 100 ms, and `health` in under 2 s.
- **NFR-3** Wrapper overhead is under 2 % CPU while recording, excluding FFmpeg. With the still feed at 5 fps, the extra FFmpeg CPU is under 5 % of one core at 1080p30 on the reference machine.
- **NFR-4** **Memory is steady:** after a 5-minute warm-up, the wrapper's RSS grows by less than 10 MB over 60 minutes, and FFmpeg's private bytes grow by less than 10 %. The wrapper's RSS stays under 100 MB, including the still frame buffers.
- **NFR-5** Releases are reproducible, with a pinned Go version, a pinned FFmpeg URL and SHA-256 values, and an SBOM.
- **NFR-6** Docs: README, protocol, integrating (installer licence obligations, degradation, recovery), security and contributing.

## 7. Testing requirements
- **T-1 Strict TDD:** every behaviour starts with a failing test, **committed alone first** (a `test:` commit), followed by the `feat:` or `fix:` commit. Reviewers check the commit order.
- **T-2 No hardware:** integration tests use `lavfi:testsrc2` and `lavfi:sine` with the real pinned FFmpeg.
- **T-3 Fake FFmpeg:** a Go helper binary (`fakeffmpeg`) driven by env vars. It can:
  - log its argv;
  - exit with code N;
  - return canned `-version`, `-encoders` and `-list_devices` text;
  - ignore `q`;
  - hang;
  - write a truncated file;
  - **emit raw frames with an embedded frame counter on the still pipe**;
  - **emit device-lost stderr after N frames**;
  - **fail with ENOSPC**.
- **T-4** Golden argv tests for every preset, input, container and platform, including the split-filter still feed and the remux command.
- **T-5** Fuzz and table tests for the validators, with an injection corpus.
- **T-6** Every CLI and pipe response validates against the JSON Schema.
- **T-7 Platform tests:**
  - Windows: Job Object, Ctrl+Break, named mutex, dshow parsing fixtures.
  - Linux: process group, `flock`, v4l2 fixtures, and a small `tmpfs` for the disk-full tests (`sudo` is available on CI runners).
- **T-8 Data safety:** fixtures are synthetic only. **No real-world recordings or personal data** ever appear in the repo, issues or CI artefacts.
- **T-9 CI guards:** the banned-words check, `CGO_ENABLED=0`, no FFmpeg binding modules, a check that the binary imports no `av*` or `x264` libraries, SPDX MIT headers, and **a check that the binary contains no `net.Listen`** (v1 has no listener).
- **T-10** The **soak job** (AC-16) runs nightly and before each release on `windows-latest`, and on a maintainer's Windows PC as part of the release checklist with a real device.

## 8. Acceptance criteria (each maps to a test or checklist item)

| ID | Criterion | Verified by |
|---|---|---|
| AC-1 | `record lavfi:testsrc2 → out.mp4 --duration 5s --preset high` produces a verified, playable H.264 MP4 of 5 s ±0.5 s, via MKV and a remux, on Windows and Linux | Integration test |
| AC-2 | `stop` during a recording gives `status: complete`, `finalised_by: q` within 5 s, and a verified MP4 | Integration test |
| AC-3 | A fake FFmpeg that ignores `q` is escalated to signal, then kill. The result is `partial`, the exit code is 6 or 7, the MKV is kept, and no orphan process is left | Fake-ffmpeg test |
| AC-4 | Killing the tool itself leaves no `ffmpeg` process running (Job Object on Windows, Pdeathsig on Linux) | Platform tests |
| AC-5 | A still at `00:00:02` from a 5 s file gives a PNG of the right size. `00:00:12` gives `E_SEEK_OUT_OF_RANGE` with exit 5 | Integration test |
| AC-6 | Every injection-corpus input is rejected with exit 2, and FFmpeg is **never spawned** | Fuzz, table and argv-log tests |
| AC-7 | `health --json` gives `available` with the pinned GPL FFmpeg, `degraded/no_x264` with a fake FFmpeg that has no x264, and `unavailable` with exit 3 when FFmpeg is missing. All within 2 s, and the output reports `http: false` | Tests |
| AC-8 | Every CLI and JSON-lines pipe response validates against `schema/v1` | Protocol tests |
| AC-9 | *(changed: previously HTTP binding)* v1 opens **no listening sockets** in any mode, and `serve` accepts only `--stdio` | A socket-scan test during `serve --stdio` and `record`, plus a CI guard |
| AC-10 | Logs contain no frame or file bytes, paths appear as basenames by default, and there is no network egress | Log-scan test |
| AC-11 | The release zip contains `ffcr(.exe)`, `LICENSE` (MIT), `NOTICE`, `ffmpeg/ffmpeg(.exe)`, `ffmpeg/ffprobe(.exe)`, `ffmpeg/COPYING.GPL`, `ffmpeg/BUILDINFO.txt` and `SHA256SUMS`, and the BtbN source archive is mirrored on the release | Release check |
| AC-12 | The CI guards pass: banned-words check, no cgo or libav, SPDX headers, no listener | CI |
| AC-13 | Device listing parses the captured dshow and v4l2 fixture outputs correctly | Unit tests |
| AC-14 | **Still during a recording:** 50 still requests during a 60 s recording each produce a full-resolution image, while the recording continues **with no gap**. The MKV frame count is within ±1 frame of duration × fps, there is no PTS gap larger than 1.5 frame intervals, `drop_frames` is 0, and FFmpeg is never restarted. Still latency (request to finalised file) is **p95 ≤ 500 ms** and p99 ≤ 1 s, and each frame is ≤ 250 ms old at `still_fps` 5. This is verified with the fake FFmpeg (deterministic) **and** a real lavfi 1280×720 @ 30 fps integration test on Windows and Linux. On a maintainer's PC, at 1080p30 with a real device, it's a release-checklist item | Fake and integration tests, plus a checklist item |
| AC-15 | **MKV by default, with a remux on a clean stop:** every recording is written to MKV first. A clean stop to `.mp4` remuxes with stream copy (the argv contains `-c copy` and no encoder, and the codec parameters are identical). The MP4 is verified (streams match, duration ±0.5 s or ±0.5 %) **before** the MKV is touched, and the MKV is then deleted (default `keep_source=false`) or kept (`keep_source=true`). If verification fails, the MKV is kept and `E_REMUX_FAILED` is returned. A recording killed mid-write leaves an MKV that `ffprobe` can read, and `recover` turns it into a verified MP4 | Integration and fake tests |
| AC-16 | **60-minute soak on Windows:** a 60-minute `lavfi:testsrc2` 1280×720 @ 30 fps recording on `windows-latest` (nightly and pre-release) produces a 60 min ±1 s file with `drop_frames` = 0, no PTS gap larger than 1.5 frame intervals (no dropped segments) and steady memory (NFR-4). It's repeated with a real device on a maintainer's PC before release | Soak job, plus a checklist item |
| AC-17 | **Device unplugged mid-recording:** the tool returns `E_DEVICE_LOST` (exit 4) with `stop_reason: device_lost` within `no_frames_timeout` + 5 s (default 5 s, configurable), the MKV is playable up to the loss (`ffprobe` duration within 1 s of the last progress time), and no process is left behind. This is simulated with the fake FFmpeg (device-lost stderr, then a stall) and with a real FFmpeg whose input source is cut mid-stream (a test-only source behind a build tag). **Negative case:** when frames keep arriving but are **black or no-signal** (lavfi `color=black` for 30 s, and the fake FFmpeg sending black or no-signal frames), the tool does **not** report device loss. The recording continues and finishes `complete` with no `device_lost` event. A real USB unplug on Windows is a checklist item | Fake and integration tests, plus a checklist item |
| AC-18 | **Low or full disk** (thresholds configurable):<br>• Free space below `min_free_start` (default 10 GiB) at the start: the tool refuses with `E_DISK_LOW` (exit 9) and doesn't spawn FFmpeg.<br>• Free space falls below `min_free_stop` (default 2 GiB) during a recording: the recording stops gracefully (`finalised_by: q`, `stop_reason: disk_low`) **before** any write fails, and the MKV is playable.<br>• Free space is less than the MKV's size before the remux: the remux is skipped, the MKV is kept, the tool returns `E_DISK_LOW` with `status: partial`, and a later `recover` succeeds once space is freed.<br>• Overriding the thresholds per request works. A real ENOSPC gives `E_DISK_FULL` with the MKV kept and readable. This is tested with an injectable free-space probe (unit), a small Linux tmpfs (integration) and the fake FFmpeg's ENOSPC mode | Tests |
| AC-19 | **Two recordings on one device:** a second `record` on a device that is already recording is refused with `E_DEVICE_BUSY` (exit 4), naming the holding session or process ID. This applies both within the same instance and from a second `ffcr` process, and the first recording continues unaffected (no gap; frame count as in AC-14) | Fake and integration tests on Windows (named mutex) and Linux (`flock`) |

## 9. Out of scope / later list
- **HTTP mode on loopback:** v1.1, **only if a calling app needs it**. It would need a design review (token, Host check, no CORS) before it's added.
- **H.264 patent licensing:** open with any build. It must be resolved before commercial release.
- **Our own CI build of FFmpeg from source.** It replaces the pinned BtbN build later (D3).
- Hardware encoder support (NVENC, QSV, AMF, VAAPI) behind an explicit `encoder` option, with auto-selection later.
- Streaming or network I/O, a GUI or overlays, audio-only recording, and editing.
- macOS as a release-blocking platform.
- Authenticode code-signing (needs the org certificate).

## 10. Resolved decisions
1. Repo name and org: `ffmpeg-capture-runner` under the `senlite` GitHub org, binary `ffcr`.
2. Go; MIT for the tool; FFmpeg run as a separate GPL program (never linked, never vendored as source); a pinned BtbN build with a mirrored source archive for the initial releases.
3. MKV retention default: `keep_source=false`.
4. Disk and no-frames defaults: 10 GiB free to start, stop at 2 GiB, free space at least the MKV's size before the remux, and a 5 s no-frames timeout, all configurable.
