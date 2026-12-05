# Contributing

- Work test-first: commit the failing test alone (`test: ...`), then the change that makes it pass (`feat: ...` or `fix: ...`).
- Keep the project generic. Run `bash scripts/banned-words.sh` before every commit (Git Bash works on Windows). CI fails if it finds a banned word.
- Use synthetic test data only (`lavfi` sources and the fake FFmpeg). Never commit real recordings.
- Do not link FFmpeg libraries or vendor FFmpeg source. The tool only runs the `ffmpeg` and `ffprobe` executables.
- Pull requests need maintainer approval before merging.
