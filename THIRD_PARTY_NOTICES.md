# Third-party notices

## FFmpeg (GPL), run as a separate program

`ffcr` does **not** include, link or vendor FFmpeg. It starts the `ffmpeg` and `ffprobe` command-line programs as **separate processes** and talks to them only through command-line arguments, standard input, standard output and standard error. `ffcr` never loads `libav*`, `libsw*`, `libx264` or any other FFmpeg library, and is built with `CGO_ENABLED=0`.

Release bundles of `ffcr` may ship a ready-made FFmpeg build next to the `ffcr` binary, as **separate files** (`ffmpeg/ffmpeg`, `ffmpeg/ffprobe`). That build is:

| Item | Value |
|---|---|
| Provider | BtbN FFmpeg-Builds, <https://github.com/BtbN/FFmpeg-Builds> |
| Build flavour | `gpl` (built with `--enable-gpl`, including libx264) |
| Pinned release tag | `autobuild-2026-12-03-12-48` (FFmpeg n8.1.4, GPL) |
| Windows asset | `ffmpeg-n8.1.4-win64-gpl-8.1.zip` SHA-256 `c20a76695d3f14e1a2fb5923782522d58ebda1937ec97c077ae39a5b388aa517` |
| Linux asset | `ffmpeg-n8.1.4-linux64-gpl-8.1.tar.xz` SHA-256 `e832b4561680cc0980dbeac8f02c6dcdb5a1a5f97ae8f9ea689df280603bc826` |
| FFmpeg source archive | <https://github.com/FFmpeg/FFmpeg/archive/refs/tags/n8.1.4.tar.gz> SHA-256 `accaca88bdcfa2ee534ab8fbd49c8d6ec204067f203e4113e02dc9c8cb8446b0` |
| Build scripts source archive | <https://github.com/FFmpeg-Builds/FFmpeg-Builds/archive/refs/tags/autobuild-2026-12-03-12-48.tar.gz> SHA-256 `224a8b0de0cf3828661b4bcfefe6816105f3e3db57205ae595ce09f52ee41171` |
| Record | `packaging/ffmpeg.lock.json` |
| Licence | GNU General Public License. The exact version is recorded in `ffmpeg/BUILDINFO.txt` and in the `-version` and `-buildconf` output of the pinned build |
| Licence text | `ffmpeg/COPYING.GPL`, included in every release bundle |
| Corresponding source | The FFmpeg, x264 and other GPL component source archives for the pinned build are mirrored as assets of the matching GitHub release of this repository and linked from the `NOTICE` file in the release |

FFmpeg is a trademark of Fabrice Bellard, originator of the FFmpeg project. FFmpeg licensing details: <https://ffmpeg.org/legal.html>.

**If you redistribute a bundle that contains FFmpeg**, you must include `NOTICE` and `ffmpeg/COPYING.GPL`, keep FFmpeg as a separate file, and make the corresponding source available as the GPL requires. The MIT licence of `ffcr` itself does not change the licence of FFmpeg, and the GPL of FFmpeg does not extend to `ffcr` or to applications that only run it as a separate program.

This file is not legal advice.

## Go dependencies

The standard library is used wherever possible. Planned third-party Go modules, each added only with its licence recorded here:

| Module | Licence | Use |
|---|---|---|
| `golang.org/x/sys` | BSD-3-Clause | Windows Job Objects, Ctrl+Break and named mutexes. Not linked yet |
| `github.com/santhosh-tekuri/jsonschema/v6` | Apache-2.0 | JSON Schema checks in tests only |
| `golang.org/x/text` | BSD-3-Clause | Pulled in by the JSON Schema test module |
