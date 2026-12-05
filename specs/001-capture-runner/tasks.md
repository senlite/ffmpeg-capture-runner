# Tasks: ffmpeg-capture-runner (working name)

**Inputs:** `spec.md` v0.4 and `plan.md`.

**TDD rule:** every **[T]** task is a failing test **committed alone first** (`test: …`). The **[I]** task after it makes the test pass (`feat:` or `fix:`).

**Labels:**
- `[P]` means the task can run in parallel with others.
- `[W]` means Windows-specific; `[L]` means Linux-specific.
- `[AC-n]` links the task to an acceptance criterion.

**Data:** synthetic data only (lavfi, the fake FFmpeg, text fixtures). No real recordings and no personal data.

**Gates:**
- T124 (publishing a release, tagging v1.0.0) needs **maintainer approval**.
- Merging to `main` needs maintainer approval.

**v1 scope:** CLI and the JSON-lines pipe only. **No HTTP tasks in v1.** HTTP is in the v1.1 backlog (B01).

## Phase 0: Bootstrap
- [x] T000 Create the public repo `senlite/ffmpeg-capture-runner` (decisions D1 to D3 confirmed).
- [x] T001 Skeleton (README, LICENSE, THIRD_PARTY_NOTICES, `go.mod`, the Spec Kit layout and the first CI workflow already exist; add the rest):
  - `go.mod` (no cgo) and the layout from plan §3;
  - `LICENSE` (MIT), the `NOTICE` placeholder, `README`;
  - `CONTRIBUTING.md` (test-first rule) and `SECURITY.md`.
- [x] T002 [P] `guards.yml`, with a self-test written first for each guard. It checks:
  - the banned-words check (`scripts/banned-words.sh`, already present; add its self-test);
  - `CGO_ENABLED=0`;
  - no FFmpeg binding modules;
  - SPDX MIT headers;
  - **no `net.Listen` or HTTP server symbols in the release binary**;
  - the `testsource` tag absent from release builds.

  [AC-9] [AC-12]
- [x] T003 [P] `ci.yml` matrix: windows-latest and ubuntu-latest × unit and integration.
- [x] T004 [P] `packaging/ffmpeg.lock.json`: the **BtbN** GPL win64 and linux64 builds, with SHA-256 values and the source-archive URLs and checksums.
  - [T] `fetch-ffmpeg.ps1` and `.sh` fail on a bad checksum.
  - [I] Implement the fetch scripts.
- [x] T005 `tools/fakeffmpeg` with these modes:
  - log the argv it receives;
  - exit with code N;
  - canned `-version`, `-encoders` and `-list_devices` output;
  - ignore `q`;
  - hang;
  - write a truncated MKV;
  - **emit PPM frames with an embedded counter and PTS on stdout at a set fps**;
  - **emit device-lost stderr after N frames, then stall**;
  - **emit black or no-signal frames (uniform black PPM, or a no-signal placeholder) at normal fps for N seconds**;
  - **fail with ENOSPC after N bytes**;
  - **report the time it spends blocked on stdout writes**.

  [T] Self-tests, then [I] implement the fake.

## Phase 1: Pure core
- [x] T010 [T] Error codes and exit-code mapping, including the new `E_DEVICE_LOST`, `E_DISK_LOW` and `E_DISK_FULL` (exit 9), and `E_REMUX_FAILED` and `E_STILL_FAILED`.
- [x] T011 [I] `internal/protocol`: the error codes and exit mapping.
- [x] T012 [T] [P] Source parser: `file:`, `dshow:`, `v4l2:` and the `lavfi:` allowlist. Rejects protocol prefixes, a leading `-`, newlines and NUL.
- [x] T013 [I] Implement the source parser.
- [x] T014 [T] [P] Path validation: Windows drive and UNC paths, `\\?\`, spaces and Unicode, traversal, the extension allowlist (`mp4` and `mkv`; `png` and `jpg`), refusing to overwrite, and a missing parent directory.
- [x] T015 [I] Implement path validation.
- [x] T016 [T] [P] Number, enum, timestamp and duration bounds. Also size parsing for `--min-free-start` and `--min-free-stop` (`10GiB`, `500MB`), `--no-frames-timeout` from 1 to 60 s, `--still-fps` from 1 to 10, the boolean `--keep-source` / `keep_source`, and that the config defaults (10 GiB, 2 GiB, 5 s, false) are overridable per request.
- [x] T017 [I] Implement these validators.
- [x] T018 [T] Fuzz targets and the injection corpus. [AC-6]
- [x] T019 [I] Fix whatever the fuzzers find, until a 60 s fuzz run is clean.
- [x] T020 [T] Golden argv tests for every preset × input × platform, including:
  - the **record split graph** (MKV output and the PPM still feed on `pipe:1`, with no `-nostdin`);
  - the **remux** (`-map 0 -c copy -movflags +faststart`, with no encoder options);
  - the still-from-file command;
  - the mpeg4 fallback.
- [x] T021 [I] `internal/argv` and the preset table.
- [x] T022 [T] [P] JSON Schema samples for every op and event, including the still-during-recording result, the `warning` event, the finalised result (FR-14) and `recover`. **No HTTP schema.**
- [x] T023 [I] The schemas and Go types.

## Phase 2: Discovery
- [x] T030 [T] FFmpeg resolution order and `E_FFMPEG_NOT_FOUND` (exit 3).
- [x] T031 [I] `ffmpeg.Locate`.
- [x] T032 [T] Capability parsing (GPL, libx264, input formats) from canned text.
- [x] T033 [I] Implement the capability parser.
- [x] T034 [T] `health --json` against the fake: `available`, `degraded` (`no_x264`, checksum mismatch), `unavailable` with exit 3, finishing within 2 s even when the fake hangs, and `capabilities.http == false`. [AC-7]
- [x] T035 [I] `health` and `version`.
- [x] T036 [T] Integration: with the pinned BtbN FFmpeg, `health` reports `available` with libx264. [AC-7]
- [x] T037 [I] Implement whatever T036 shows is missing.

## Phase 3: Stills (not recording), probe and devices
- [x] T040 [T] A still at `00:00:02` gives a PNG. `00:00:12` gives `E_SEEK_OUT_OF_RANGE` with exit 5. [AC-5]
- [x] T041 [I] Implement still from a file.
- [x] T042 [T] A still from a live lavfi source, with golden tests for the dshow and v4l2 variants.
- [x] T043 [I] Implement live stills.
- [x] T044 [T] [P] `probe` on the test file, with errors mapped to structured errors.
- [x] T045 [I] Implement `probe`.
- [x] T046 [T] [P] [W] Parse dshow device-list fixtures. [AC-13]
- [x] T047 [I] Implement dshow parsing.
- [x] T048 [T] [P] [L] Parse v4l2 device-list fixtures. [AC-13]
- [x] T049 [I] Implement v4l2 parsing.

Review of the device tasks (T046–T049):
- [x] Pinned dshow fixture, type read from the trailing parenthesis, CRLF kept. [AC-13]
- [x] Names keep an embedded quote, parentheses, and UTF-8. Identical names stay distinct by alternative name.
- [x] A non-empty listing that yields no devices returns `E_FFMPEG_INCOMPATIBLE`. An empty listing does not.
- [x] Fuzz targets cover both parsers.
- [x] Linux devices come from `/dev/video*` and sysfs. A text line that is not a `/dev/video*` node does not rename the next device. `/dev/media*` and metadata nodes stay out.
- [x] Parser tests run on Windows and Linux.

## Phase 4: Record, stop, the MKV-to-MP4 flow and recover
- [ ] T050 [T] Integration: record lavfi to `out.mp4` for 5 s with `--preset high`. A `.rec.mkv` is written first, then remuxed, and the MP4 is a verified H.264 file of 5 s ±0.5 s. [AC-1]
- [ ] T051 [I] The `session` record flow and the `proc` spawn, writing MKV.
- [ ] T052 [T] Progress parser, including `drop_frames` and `dup_frames`, and the stderr ring buffer.
- [ ] T053 [I] Implement the progress parser.
- [ ] T054 [T] `stop` on a real FFmpeg gives `complete` with `finalised_by=q` within 5 s, and the MP4 is verified. [AC-2]
- [ ] T055 [I] Implement the `q` stop.
- [ ] T056 [T] The fake ignores `q`, so the stop escalates to signal, then kill. The result is `partial`, the exit code is 6 or 7, the MKV is kept, and nothing is left behind. [AC-3]
- [ ] T057 [I] Stop escalation (`proc_windows.go` and `proc_unix.go`).
- [ ] T058 [T] [W] Killing `ffcr` leaves no `ffmpeg` process (Job Object). [AC-4]
- [ ] T059 [T] [L] The same check via Pdeathsig and the process group. [AC-4]
- [ ] T060 [I] Implement the orphan prevention that T058 and T059 test.
- [ ] T061 [T] **Remux verification** [AC-15]:
  - (a) the remux argv uses stream copy with no encoder, and the MP4's codec parameters equal the MKV's (ffprobe `codec_name`, `profile`, `width`, `height`, `extradata` hash);
  - (b) verification passes, and only after that is the MKV deleted (`keep_source=false`, the default) or renamed to `<base>.mkv` (`keep_source=true`);
  - (c) the fake makes the remux produce a short or corrupt MP4, so verification fails: `E_REMUX_FAILED`, the MKV is kept, and no MP4 is left;
  - (d) an `.mkv` output gets no remux.
- [ ] T061b [T] **Space check before the remux:** the fake free-space probe reports free space < the MKV's size at clean stop. The remux isn't run (argv log), the MKV is kept, and the result is `E_DISK_LOW` (exit 9), `status: partial`, with `needed_bytes` and `free_bytes`. Once the probe reports enough space, `recover` produces a verified MP4 and applies `keep_source`. [AC-18]
- [ ] T062 [I] Implement the remux, verify and `keep_source` flow, including the space check before the remux (shared with `recover`).
- [ ] T063 [T] **Crash survival** [AC-15]:
  - a real FFmpeg recording is killed at a random time between 3 and 10 s;
  - the `.rec.mkv` can be read by `ffprobe` and is at least 2 s long;
  - `recover --input x.rec.mkv --output x.mp4` produces a verified MP4.
- [ ] T064 [I] Implement `recover` and the unclean-end result (`partial`, `mkv` path).
- [ ] T065 [T] Shutting down the tool (SIGTERM, Ctrl+C, or stdin closing) stops sessions gracefully and finalises them.
- [ ] T066 [I] Implement graceful shutdown.

## Phase 5: Still during recording (in v1) [AC-14]
- [ ] T070 [T] `stillfeed` unit tests:
  - PPM parsing (headers, partial reads, frames split across reads);
  - the latest-frame double buffer (a request always gets the newest complete frame);
  - the encode runs off the reader goroutine.
- [ ] T071 [I] Implement `internal/stillfeed`.
- [ ] T072 [T] **Backpressure:** the fake emits PPM frames at 1080p and 5 fps. While 2 stills encode at the same time, the fake's longest blocked write is at most 50 ms. The reader watchdog fires `E_INTERNAL` when reading is artificially paused for more than 1 s.
- [ ] T073 [I] The reader goroutine and watchdog.
- [ ] T074 [T] **Latency and freshness (fake, deterministic):**
  - send 50 still requests during a recording;
  - p95 latency is ≤ 500 ms and p99 ≤ 1 s, measured from the request being received to the file being renamed;
  - each frame's age (request time minus the frame's counter timestamp) is ≤ 250 ms at `still_fps=5`;
  - each output image decodes at full resolution;
  - more than 2 pending requests gives `E_BUSY`.
- [ ] T075 [I] Implement the `still {session_id}` op in the stdio server and session (atomic write, fsync, `latency_ms`, `frame_pts_s`).
- [ ] T076 [T] **Continuity (real FFmpeg, lavfi 1280×720 @ 30 fps, Windows and Linux):**
  - a 60 s recording with 50 stills spread across it;
  - the MKV frame count is within ±1 of 60 × 30, with no PTS gap larger than 1.5/30 s, and `drop_frames` stays 0;
  - FFmpeg's PID is unchanged throughout;
  - still latency p95 is ≤ 500 ms.
- [ ] T077 [I] Tune the still feed (`still_fps`, PNG `BestSpeed`, buffer reuse) until T076 passes on both runners.

## Phase 6: Guards
- [ ] T080 [T] **Device lock, same instance:** a second `record` on the same device gives `E_DEVICE_BUSY` (exit 4) with `held_by_session`. The first recording continues, with continuity checked as in T076. [AC-19]
- [ ] T081 [T] **Device lock, second process:** a second `ffcr` process gives `E_DEVICE_BUSY` with `held_by_pid`. The lock is released after the first process is killed (abandoned mutex on Windows, flock on Linux). Runs on [W] and [L]. [AC-19]
- [ ] T082 [I] `internal/devlock`, plus the per-instance `--max-recordings` limit (`E_BUSY`, exit 8).
- [ ] T083 [T] **Disk low before start:** with the fake free-space probe at 9.9 GiB and the default `min_free_start` of 10 GiB, the result is `E_DISK_LOW` (exit 9) and FFmpeg is never spawned. At 10 GiB the recording starts. With a per-request override of 5 GiB, the recording starts at 9.9 GiB. [AC-18]
- [ ] T084 [T] **Disk low during a recording:** the fake probe drops below `min_free_stop` (default 2 GiB; one case with an override) at t=4 s. The tool does a graceful stop (`finalised_by=q`, `stop_reason=disk_low`) and sends a `warning` event, and the MKV is playable. The space check before the remux (T061b) decides whether the MP4 is made. [AC-18]
- [ ] T085 [T] [L] **Real disk full:** a 64 MiB tmpfs with `--min-free-start 32MiB --min-free-stop 16MiB` stops cleanly before ENOSPC. With both thresholds set to 0 and the fake's ENOSPC mode, the result is `E_DISK_FULL` (exit 9) with the MKV kept and readable. [AC-18]
- [ ] T086 [I] `internal/diskfree` and the disk guard.
- [ ] T087 [T] **Device lost (fake):** after 90 frames the fake prints dshow device-removal stderr and stalls. Within `no_frames_timeout` + 5 s (default 5 s; one case with an override of 2 s) the result is `E_DEVICE_LOST` (exit 4), `stop_reason=device_lost`, the MKV is playable (duration within 1 s of the last progress time), and no process is left behind. [AC-17]
- [ ] T088 [T] **Device lost (real FFmpeg, `testsource` tag):** the test pipe source stops writing without closing, and the no-frames detector triggers the same outcome as T087. Runs on [W] (named pipe) and [L] (FIFO). [AC-17]
- [ ] T087b [T] **Black or no-signal frames are not device loss (fake):** the fake sends 30 s of black or no-signal frames at normal fps, with `no_frames_timeout=5s`. No `device_lost` event fires, the recording continues, and a later `stop` gives `complete`. [AC-17]
- [ ] T088b [T] **Black or no-signal frames are not device loss (real FFmpeg):** the input switches from lavfi `testsrc2` to `color=black` for 30 s (an allowlisted generator, or a `testsource` sequence). The same assertions as T087b hold, the MKV frame count shows continuity, and the argv contains no `blackdetect`. Runs on [W] and [L]. [AC-17]
- [ ] T089 [I] The device-lost regex table and the no-frames detector (based on frame count only, configurable timeout), plus `internal/testsource` (test builds only).

## Phase 7: stdio server
- [ ] T090 [T] `serve --stdio` round trip for every op, with every message checked against the schema. Malformed lines give `E_USAGE`. `serve` with any flag other than `--stdio` gives `E_USAGE`. [AC-8] [AC-9]
- [ ] T091 [I] Implement the stdio server.
- [ ] T092 [T] **Socket scan:** while `serve --stdio` and `record` are running, the process holds no listening TCP or UDP sockets (`netstat`/`Get-NetTCPConnection` on Windows, `/proc/net` on Linux). [AC-9]
- [ ] T093 [I] Implement whatever T092 shows is missing.

## Phase 8: Logging and privacy
- [ ] T100 [T] Log scan after a recording, a still during the recording and a remux:
  - no image, PPM or file bytes;
  - no base64;
  - basenames by default;
  - no egress.

  [AC-10]
- [ ] T101 [I] `internal/logx` redaction.

## Phase 9: Packaging and release (BtbN pin, D3)
- [ ] T110 [T] Release-layout check. AC-11 contents:
  - `ffcr(.exe)`, `LICENSE` (MIT) and `NOTICE`;
  - `ffmpeg/ffmpeg(.exe)` and `ffmpeg/ffprobe(.exe)`;
  - `ffmpeg/COPYING.GPL`;
  - `BUILDINFO.txt` containing `--enable-gpl`, `--enable-libx264`, the BtbN tag and the source URLs;
  - `SHA256SUMS`;
  - the source archives attached to the release.
- [ ] T111 [I] `release.yml`: fetch and verify BtbN, mirror the source archives, render NOTICE, write the checksums and the SBOM.
- [ ] T112 [P] `docs/integrating.md`:
  - the caller contract (health and degradation);
  - **scanning for orphaned `*.rec.mkv` files on start and calling `recover`**;
  - `keep_source` and the disk thresholds (10 GiB to start, 2 GiB stop, MKV-size check before the remux), and how apps override them;
  - the installer licence obligations.
- [ ] T113 [P] `docs/protocol.md` and `docs/security.md` (no sockets in v1, argument injection, orphan processes).
- [ ] T114 A dry-run release candidate on a draft release, with AC-11 checked by hand.

## Phase 10: Hardening, soak and v1.0.0
- [ ] T120 [T] [W] **60-minute soak job** (`soak.yml`):
  - lavfi 1280×720 @ 30 fps, with the still feed on and a still every 30 s;
  - wrapper RSS and FFmpeg private bytes sampled every 10 s;
  - asserts: duration 60 min ±1 s, `drop_frames` = 0, no PTS gap larger than 1.5 frame intervals, and memory growth within NFR-4.

  It starts red (the job exists before the tuning work). [AC-16]
- [ ] T121 [I] Fix any leaks or drift that T120 finds.
- [ ] T122 [W] End-to-end Windows Unicode, space and long-path tests, plus a nightly fuzz soak.
- [ ] T123 **Release checklist on a maintainer's PC** (real device, synthetic scene only):
  - a 60-minute soak [AC-16];
  - stills during the recording at 1080p30 with p95 ≤ 500 ms [AC-14];
  - a USB unplug mid-recording [AC-17].
- [ ] T124 Review pass: code, licences, and every AC from AC-1 to AC-19. Then tag `v1.0.0`, **with maintainer approval**.

## Backlog (not in v1)
- [ ] B01 **HTTP mode on loopback (v1.1), only if a calling app needs it.** Token, Host check, no CORS and loopback-only binding, with its own spec addendum and ACs.
- [ ] B02 **H.264 patent licensing question.** Open with any build; decide before commercial release.
- [ ] B03 **Our own CI build of FFmpeg from source,** replacing the BtbN pin (later).
- [ ] B04 Hardware encoders behind an explicit `encoder` option, with auto-selection later.
- [ ] B05 Authenticode signing.
- [ ] B06 Make macOS a release-blocking platform.

## Dependencies
- Phase 0 blocks everything.
- Phase 1 blocks Phases 2 to 7.
- Phase 2 blocks Phases 3 and 4.
- Phase 4 blocks Phases 5 and 6.
- Phases 5 and 6 can run in parallel.
- Phase 7 needs Phases 4 and 5.
- Phase 8 can run alongside Phases 4 to 7.
- Phase 9 needs Phases 2 to 4.
- Phase 10 comes last.
