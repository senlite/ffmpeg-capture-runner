# Implementation Plan: ffmpeg-capture-runner (working name)

**Spec:** `spec.md` v0.4. **Status:** accepted for implementation.
**Decisions D1 to D3** (Go; MIT tool with FFmpeg as a separate GPL file; pinned BtbN build with a mirrored source) are settled.

## 1. Technical context

| Item | Decision | Why |
|---|---|---|
| Language | **Go 1.23+**, `CGO_ENABLED=0` (D1) | A single static `.exe` with no runtime. `os/exec` takes argv arrays, and `x/sys/windows` gives Job Objects, Ctrl+Break and named mutexes. Go has built-in fuzzing, and its standard library includes `image/png` and `image/jpeg` for stills. Python would need a bundled interpreter, which is larger, slower to start and more prone to antivirus false positives |
| Dependencies | Standard library and `golang.org/x/sys`, plus a JSON Schema validator for tests only | A small licence surface |
| Wrapper licence | **MIT** (D2) | The wrapper only spawns FFmpeg |
| FFmpeg | A **pinned BtbN GPL build** (win64 and linux64) with libx264, shipped as separate files. The **source archive is mirrored** on our release (D3) | Fast to adopt for the initial releases. Our own CI build comes later |
| Interfaces | **CLI and a JSON-lines pipe only**, with no sockets (D4) | Smallest attack surface. HTTP is v1.1, only if needed |
| Container | **MKV while recording**, then a stream-copy remux to MP4 on a clean stop (D6) | Survives crashes and power cuts, and gives a playback-friendly export |
| Testing | `go test`, fuzzing, `fakeffmpeg`, lavfi integration tests, and a Windows soak job | No hardware needed |
| Targets | windows/amd64 and linux/amd64 (first-class), linux/arm64 (should work), darwin (best effort) | |

## 2. Constitution check
1. Test-first, with the failing test committed alone.
2. Process boundary: no cgo, no bindings, no shell, **no listening sockets in v1**.
3. Generic: no domain vocabulary, enforced by the banned-words check.
4. Least privilege: allowlisted options only, and no telemetry.
5. Synthetic data only. Frames exist only in memory and in the files the caller asked for.
6. Licence hygiene: the MIT wrapper and the GPL FFmpeg are kept separate, with a complete NOTICE and a mirrored source.
7. Never delete an unverified recording.

## 3. Repository layout

```
/cmd/ffcr/main.go
/internal/request/      # types, validation, allowlists (pure; fuzzed)
/internal/argv/         # pure argv builders: record (split graph), still, remux, probe; preset table (golden tests)
/internal/ffmpeg/       # locate, capability probe, checksum, ffprobe verify
/internal/proc/         # spawn + stop escalation; proc_windows.go (Job Object, CTRL_BREAK), proc_unix.go (pgid, Pdeathsig)
/internal/session/      # record lifecycle, MKV→MP4 remux/verify/keep_source, recover, guards (disk thresholds, no-frames/device-lost)
/internal/stillfeed/    # PPM frame reader, latest-frame double buffer, PNG/JPG encode, atomic write
/internal/devlock/      # per-device lock: lock_windows.go (named mutex), lock_unix.go (flock)
/internal/diskfree/     # free-space probe interface (+ fake for tests)
/internal/devices/      # dshow listing parser; Linux lists /dev/video* and sysfs names
/internal/protocol/     # envelopes, error codes, exit mapping
/internal/server/       # stdio JSON-lines server only (no HTTP in v1)
/internal/logx/         # structured logger with redaction
/internal/testsource/   # build tag `testsource`: test-only cuttable input (never in release builds)
/schema/v1/*.json
/testdata/              # synthetic fixtures only
/tools/fakeffmpeg/
/scripts/banned-words.sh
/scripts/fetch-ffmpeg.{ps1,sh}
/packaging/ffmpeg.lock.json   # BtbN build URL, version, sha256, configure flags, mirrored source URLs + sha256
/packaging/NOTICE.tmpl
/docs/protocol.md docs/integrating.md docs/security.md
/LICENSE (MIT) /NOTICE /README.md /CONTRIBUTING.md /SECURITY.md
/.github/workflows/ci.yml guards.yml soak.yml release.yml
```

## 4. Key design details

### 4.1 Validate, build argv as a pure function, then spawn
`request.Validate()`, then `argv.Build()`, which returns a pure `[]string` pinned by golden tests, then `proc.Start()`, the single place a process is spawned.

### 4.2 Record pipeline: one FFmpeg process, three pipes
- **stdin** is used only for `q`.
- **stderr** carries `-progress pipe:2` blocks and error lines.
- **stdout** carries the still feed (§4.5).

The recording output is `<base>.rec.mkv` (Matroska, `-c:v libx264` with the preset, and audio if requested). The argv shape (input options are platform-specific):

```
ffmpeg -hide_banner -loglevel error -progress pipe:2 -nostats
  <input opts> -i <input>
  -filter_complex "[0:v]split=2[rec][st];[st]fps=<still_fps>[stl]"
  -map "[rec]" [-map 0:a?] <preset video opts> [audio opts] -f matroska file:<base>.rec.mkv
  -map "[stl]" -c:v ppm -f image2pipe pipe:1
```
(`-nostdin` is deliberately **not** used. The final form is frozen by golden tests.)

### 4.3 Stop escalation
1. Write `q\n` and wait for `stopGrace`.
2. Interrupt: Ctrl+Break to the process group on Windows, SIGINT to the process group on Linux. Wait 3 s.
3. Kill: `TerminateJobObject` on Windows, SIGKILL to the process group on Linux.

All timings can be injected.

### 4.4 MKV, then space check, remux, verify and keep_source
1. On a clean exit (exit code 0 after `q` or the duration ending): if the output is `.mp4`, run `ffmpeg -i file:<rec.mkv> -map 0 -c copy -movflags +faststart -f mp4 file:<out>.mp4.tmp`.
2. Verify with `ffprobe -show_streams -show_format -of json` on both files: the stream count, codec names and dimensions must match, and the durations must agree within ±0.5 s or ±0.5 %. Then confirm the MP4 can be read to the end (`ffprobe -count_packets` on the video stream).
3. If the check passes: rename the `.tmp` atomically to the final file, then apply `keep_source` (default `false` removes the `.rec.mkv`; `true` renames it to `<base>.mkv`). **Before step 1**, check that free space ≥ the MKV's size. If there isn't enough, skip steps 1 to 3, keep the MKV and return `E_DISK_LOW` (partial) so it's left for `recover`.
4. If it fails: delete the `.tmp`, keep the MKV, and return `E_REMUX_FAILED`.
5. On an unclean end: keep the MKV and report `partial`. `recover` runs steps 1 to 4 later.
6. If the output is `.mkv`, the tool just renames the recording file to the final name.

### 4.5 Still during a recording: the mechanism and why

**Chosen approach:** a `split` filter in the **same FFmpeg process** feeds a second output. That output is the uncompressed frames decimated to `still_fps` (default 5), sent as **PPM over stdout** (`-c:v ppm -f image2pipe pipe:1`).
- A dedicated goroutine in `stillfeed` **reads the pipe continuously**. It parses each PPM header (width and height are self-describing) into a **double buffer that holds only the latest frame**.
- On a still request, it takes the latest buffer (a pointer swap, not a copy) and encodes it with Go's `image/png` (`BestSpeed`) or `image/jpeg` (q 95) on a separate goroutine. It then writes `<out>.tmp`, `fsync`s it, renames it atomically and returns `frame_pts_s` and `latency_ms`.

**Why this approach:**
- **No gap:** a still never touches the encoder, the muxer or the FFmpeg process. It only reads memory, so the recording can't be interrupted.
- **Device exclusivity:** dshow and v4l2 devices usually can't be opened twice, so a second FFmpeg process is not an option.
- **Quality:** the still comes from the pre-encode frame at full resolution, with no H.264 artefacts.
- **Latency budget (p95 ≤ 500 ms):**
  - frame age is at most 200 ms at 5 fps;
  - handing over the buffer takes under 1 ms;
  - a 1080p PNG at `BestSpeed` takes about 100–250 ms (a JPEG about 30 ms);
  - the write and fsync take under 50 ms.
- **Privacy:** frames stay in memory. Nothing is written to disk except the requested still.

**Alternatives rejected:**
- **A second FFmpeg process on the device:** devices are exclusive, it doubles the load, and it adds startup latency of 1 s or more.
- **Extracting a frame from the growing MKV:** latency depends on the GOP and the flush timing, the still would be decoded H.264 (lower quality), and reading a file that's still being written races on Windows.
- **A rolling `-update 1` image file:** it writes to disk constantly (up to 5 images per second), the image can be up to 1 s stale, rename and lock races on Windows, and it puts frames on disk that nobody asked for.
- **The `tee` muxer:** it duplicates *encoded* packets, so a still would still need a decode step.

**Risk: backpressure.** If stdout isn't drained, FFmpeg blocks and the recording stalls. Mitigations:
1. The reader goroutine does no allocation and no I/O apart from reading the pipe, and only ever swaps buffers.
2. A watchdog raises `E_INTERNAL` if the reader falls behind by more than 1 s.
3. Fake-FFmpeg tests assert that its writes never block for more than 50 ms, even while 2 stills are being encoded.
4. AC-14 and AC-16 verify continuity with real FFmpeg.

**Cost:** the decimated PPM stream at 1080p and 5 fps is about 31 MB/s over a local pipe, which is negligible, and the extra FFmpeg CPU for `fps` and PPM is small (NFR-3). `still_fps` can be set from 1 to 10.

### 4.6 Guards
- **Disk:** `diskfree.Probe(path)` uses `GetDiskFreeSpaceExW` on Windows and `statfs` on Linux, behind an interface so tests can substitute a fake. The thresholds come from the tool config and can be overridden per request:
  - **At start:** free space must be ≥ `min_free_start` (10 GiB), or the tool returns `E_DISK_LOW` without spawning FFmpeg.
  - **During recording:** checked every 2 s. Below `min_free_stop` (2 GiB), the tool runs the graceful stop (§4.3) with the reason `disk_low`.
  - **Before the remux and `recover`:** free space must be ≥ the MKV's size, or the MKV is kept and `E_DISK_LOW` returned.
- **Device lost:** a table of regexes for the dshow and v4l2 I/O and device-removal error lines, plus a **no-frames detector**: no increase in the `frame=` progress counter for longer than `no_frames_timeout` (default 5 s, configurable). Either one triggers the stop with the reason `device_lost`.
  - **The detector uses frame arrival only, never content.** Black or no-signal frames still advance `frame=`, so they never count as device loss. No `blackdetect` or similar filter is used.
  - A test pins this behaviour (tasks T087b).
- **Device lock:** `devlock.Acquire(canonicalID)` uses a Windows named mutex (`Local\ffcr-dev-<sha256>`, abandoned-mutex safe) or Linux `flock`. It's taken before spawning and released on the finalised event or process death.

### 4.7 Discovery (`health`)
`ffmpeg -version` and `-encoders` run in parallel, each with a 1 s timeout. The tool parses `--enable-gpl` and `libx264`, hashes the binary (cached), and reports `capabilities` (`http: false`).

### 4.8 Test-only cuttable source (AC-17)
Behind the build tag `testsource`, which is excluded from release builds and checked by a guard:
- the test feeds real FFmpeg with raw frames over a Linux FIFO or a Windows named pipe;
- it then **stops writing without closing** to simulate an unplug, which the no-frames detector must catch;
- or it kills the writer abruptly to simulate an error path.

The fake FFmpeg covers the dshow device-removal stderr text.

## 5. FFmpeg pinning and release packaging (D3)
- `packaging/ffmpeg.lock.json` records the **BtbN** GPL build per platform:
  - the release tag, the asset URL and its SHA-256;
  - the FFmpeg version;
  - the configure flags (from `-buildconf`) and the x264 version;
  - the **source archives** for the FFmpeg tag and x264 (plus the BtbN build scripts at that tag), with their SHA-256 values.
- `release.yml` (triggered by a `v*` tag):
  1. Build `ffcr` with `-trimpath`.
  2. Fetch BtbN and verify it.
  3. Generate `BUILDINFO.txt`, and assert `--enable-gpl` and `--enable-libx264`.
  4. Fetch the source archives and **attach them to our release (the mirror)**.
  5. Render `NOTICE`.
  6. Write `SHA256SUMS` and the SBOM.
  7. Run the AC-11 check.
- Publishing a public release needs maintainer approval.
- **Later:** replace BtbN with our own reproducible FFmpeg build in CI.

## 6. CI (GitHub Actions)
- **`ci.yml`:** `{windows-latest, ubuntu-latest}` × `{unit, integration}`.
  - **unit:** vet, staticcheck, `-race` (Linux), and a fuzz smoke test.
  - **integration:** lavfi tests with the pinned FFmpeg (cached). It includes the AC-14 continuity and latency test at 720p30, and the Linux tmpfs disk tests (AC-18).
- **`guards.yml`:** checks for:
  - the banned-words check;
  - `CGO_ENABLED=0`;
  - no FFmpeg binding modules;
  - no av, x264 or swscale libraries in the binary's imports (PE and ELF);
  - SPDX MIT headers;
  - **no `net.Listen` / `net/http` server symbols in the release binary** (`go tool nm`);
  - the `testsource` tag absent from release builds;
  - the order of test commits before implementation commits (advisory at first).
- **`soak.yml`:** runs nightly and before releases on `windows-latest`: a 60-minute lavfi recording at 720p30 with the still feed on and a still every 30 s. It samples wrapper RSS and FFmpeg private bytes every 10 s, and asserts AC-16 and NFR-4. Results are kept as a CI artefact (metrics only).

## 7. Phases
0. **Bootstrap:** skeleton, licences, CI and guards, the fake FFmpeg, and the BtbN pin and fetch scripts. 
1. **Pure core:** validation, argv builders (record split graph, still, remux), presets, protocol, schemas.
2. **Discovery:** `version` and `health`.
3. **Stills** from files and live sources, `probe`, `devices`.
4. **Record:** spawn, progress, stop escalation, the **MKV, space check, remux, verify and keep_source** flow, `recover`, orphan prevention.
5. **Still during a recording** (still feed, latency, continuity).
6. **Guards:** the device lock, disk space, device lost.
7. **stdio server.**
8. **Logging and privacy.**
9. **Packaging and release** (BtbN pin, mirrored source, NOTICE).
10. **Hardening and the soak test,** then v1.0.0.

## 8. Risks and mitigations

| Risk | Mitigation |
|---|---|
| The still-feed pipe stalls the encoder | Continuous reader, watchdog, fake-FFmpeg blocking assertions, AC-14 and AC-16 |
| A 1080p PNG encode takes too long on slow PCs | JPEG option, `BestSpeed`, and the encode runs off the reader goroutine. Measured on a maintainer's PC in the release checklist |
| Windows Ctrl+Break is unreliable | `q` is the primary stop. The Job Object kill is the backstop, and the MKV still survives |
| An MP4 remux bug loses data | The MKV is never deleted unless the MP4 is verified (AC-15) |
| dshow error text changes between FFmpeg versions | The no-frames detector catches it anyway, and fixture tests run on each pin upgrade |
| A BtbN asset disappears | Mirror the binary and the source archives on our release |
| Free-space races with other writers | The guard plus FFmpeg's ENOSPC handling both keep the MKV (AC-18) |
| H.264 patents | Later (spec §9) |
