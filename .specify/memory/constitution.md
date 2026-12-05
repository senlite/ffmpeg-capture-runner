# ffmpeg-capture-runner constitution

1. **Test-first.** Every behaviour starts with a failing test, committed alone (`test:`), followed by the commit that makes it pass (`feat:` or `fix:`).
2. **Process boundary.** No cgo, no FFmpeg bindings, no shell, and no listening sockets in v1.
3. **Generic.** No domain vocabulary. `scripts/banned-words.sh` enforces this in CI.
4. **Least privilege.** Allowlisted options only, and no telemetry.
5. **Synthetic data only.** Frames exist only in memory and in the files the caller asked for. Tests use `lavfi` sources and a fake FFmpeg.
6. **Licence hygiene.** The MIT tool and the GPL FFmpeg stay separate, with a complete `NOTICE` and a mirrored source archive.
7. **Never delete an unverified recording.**
