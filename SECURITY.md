# Security

## Reporting a vulnerability

Use GitHub private vulnerability reporting on the `senlite/ffmpeg-capture-runner` repository. Do not file a public issue for a problem that is not yet fixed.

## What this tool does

`ffcr` records video and grabs still images by starting the `ffmpeg` and `ffprobe` executables. It does not link FFmpeg libraries. In v1 it does not open a listening socket and it does not send telemetry.

Callers pass allowlisted options only. There is no way to forward raw FFmpeg arguments.

## Builds

Release builds set `CGO_ENABLED=0`. A checksum mismatch for the separate FFmpeg binary is reported by `ffcr health` as a degraded status.
