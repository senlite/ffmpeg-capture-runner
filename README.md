# ffmpeg-capture-runner (`ffcr`)

A small, generic command-line tool that records video and grabs still images by **running the `ffmpeg` executable** as a separate program.

- **Records to MKV, then remuxes to MP4.** MKV survives crashes and power cuts. On a clean stop the tool remuxes to MP4 (stream copy, no re-encode), verifies the MP4, and then removes the MKV unless `keep_source` is true (default: false).
- **Stills during a recording.** The same FFmpeg process splits the video into a 5 fps raw frame feed that the tool keeps in memory. A still is saved with no gap in the recording.
- **Two ways to call it:** command-line arguments, or a JSON-lines pipe (`ffcr serve --stdio`). There is no network listener.
- **`recover`** turns an orphaned MKV (after a crash or power cut) into a verified MP4.
- **Disk guard** (all thresholds configurable): at least 10 GiB free to start, a clean stop at 2 GiB free, and enough free space for the MKV before the remux. Otherwise the MKV is kept for `recover`.
- **Device lost** after 5 s with no frames (configurable). Black or no-signal frames that keep arriving do not count as a lost device.
- **Safe by construction:** no shell, argv arrays only, allowlisted options, and no raw FFmpeg arguments from callers.

**Status:** early development. The specification is in [`specs/001-capture-runner`](specs/001-capture-runner/spec.md): [spec](specs/001-capture-runner/spec.md), [plan](specs/001-capture-runner/plan.md), [tasks](specs/001-capture-runner/tasks.md). The acceptance criteria are AC-1 to AC-19.

## Licensing: MIT tool, GPL FFmpeg as a separate program

- `ffcr` is licensed under the [MIT License](LICENSE).
- **FFmpeg is GPL software and is run as a separate binary.** `ffcr` never links FFmpeg's libraries, never loads `libav*` or `libx264`, and does not vendor FFmpeg source. It starts `ffmpeg` and `ffprobe` as separate processes and talks to them over arguments and standard streams.
- Release bundles ship FFmpeg as separate files with their own licence text (`ffmpeg/COPYING.GPL`), build information and a mirrored source archive. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and the [FFmpeg legal page](https://ffmpeg.org/legal.html).

### Pinned FFmpeg build

The initial releases use a pinned, ready-made GPL build from [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). The exact release tag, download URL and checksum are recorded in `packaging/ffmpeg.lock.json` and fetched by `scripts/fetch-ffmpeg.*` into a git-ignored `tools/` directory.

| Platform | BtbN release tag | Asset | SHA-256 |
|---|---|---|---|
| windows-amd64 | `autobuild-2026-12-03-12-48` | `ffmpeg-n8.1.4-win64-gpl-8.1.zip` | `c20a76695d3f14e1a2fb5923782522d58ebda1937ec97c077ae39a5b388aa517` |
| linux-amd64 | `autobuild-2026-12-03-12-48` | `ffmpeg-n8.1.4-linux64-gpl-8.1.tar.xz` | `e832b4561680cc0980dbeac8f02c6dcdb5a1a5f97ae8f9ea689df280603bc826` |
| source (FFmpeg) | `n8.1.4` | `FFmpeg-n8.1.4.tar.gz` | `accaca88bdcfa2ee534ab8fbd49c8d6ec204067f203e4113e02dc9c8cb8446b0` |
| source (build scripts) | `autobuild-2026-12-03-12-48` | `FFmpeg-Builds-autobuild-2026-12-03-12-48.tar.gz` | `224a8b0de0cf3828661b4bcfefe6816105f3e3db57205ae595ce09f52ee41171` |

## Using FFmpeg from another location

FFmpeg is found in this order: `--ffmpeg PATH`, the `FFCR_FFMPEG` environment variable, an `ffmpeg/` directory next to `ffcr`, then `PATH`. `ffcr health --json` reports which one it found, with its SHA-256.

## Device listing

On Windows the listing is ffmpeg's dshow output from `ffmpeg -hide_banner -list_devices true -f dshow -i dummy`. Each device line is a quoted name and a trailing type, `(video)`, `(audio)`, `(audio, video)` or `(none)`. The alternative name is the next line.

On Linux the listing is the `/dev/video*` directory. The name of `videoN` is read from `/sys/class/video4linux/videoN/name`. v4l2-ctl is not required. A node whose `index` file is not 0 is omitted when another `video*` node has the same device identity, so a metadata-only node stays out and the capture node stays in.

## Development

```
bash scripts/banned-words.sh   # must pass
go vet ./...
go test ./...
```

Work is test-first. See [CONTRIBUTING.md](CONTRIBUTING.md). Security reports go through [SECURITY.md](SECURITY.md). Third-party licence notes are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and [NOTICE](NOTICE).
