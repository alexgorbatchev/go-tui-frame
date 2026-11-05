---
created_on: 2026-10-02 14:14
last_modified: 2026-11-05 15:47
status: current
---

# Record the demo with pressed keys

This guide reproduces `assets/demo.gif` for maintainers. Run commands from the
repository root. The tape sends actual browser key events to the wrapper: the
Ctrl+B prefix, then 1, 2 or 3. It does not use `--showcase`, synthetic terminal
reports, or action labels. The browser overlay observes native key-down/key-up
events. For Ctrl+B, then 1, it records `Ctrl ↓`, `B ↓`, `B ↑`, `Ctrl ↑`, `1 ↓`,
and `1 ↑` and shows the latest four; held keys are highlighted and released
keys are dimmed. It does not intercept input or derive phases from chord text.

## Requirements

- Build `bin/tui-frame` using the [native build setup](native-build.md).
- Install Yazi 26.9.1, ttyd 1.7.7, Bash, Go, Bun, curl, tar, patch, and shasum.
- Install Chrome or Chromium for the recorder's native browser tests.
- Install FFmpeg for encoding. The tested macOS installation is Homebrew
  `ffmpeg-full` 9.0.2. Browser keycaps do not require libass; the PR's original
  caption mode requires the `ass` filter when `VHS_KEYCAPS` is unset.
- Install Menlo and Maple Mono Normal NF. Menlo draws the terminal and captions;
  Maple supplies Yazi's status glyphs. Different fonts can change the grid.

The recorder uses [VHS caption PR #719](https://github.com/charmbracelet/vhs/pull/719)
at `443981b2c125c35050f9fe8de15b660a9653bc84`. Its bundled terminal predates Kitty
keyboard support. The local ttyd frontend uses `@xterm/xterm` 6.1.0-beta.304 with
the native `vtExtensions.kittyKeyboard` option enabled. The VHS patch captures
the native DOM terminal screen, including its cursor and keycaps, with browser
screenshots. `VHS_KEYCAPS=true` enables the embedded browser overlay. Ctrl chords
use native browser press/release actions, spaced by the tape's `TypingSpeed`
so the recording can show each held/released phase. `CaptionOn`/`CaptionOff`
control the overlay; hiding recording also clears it.
Its normal canvas capture remains available when the environment switch is unset.

Recorder sources, downloaded dependencies, and compiled tools stay in a unique
`.cache/demo-recorder.*` directory. Keep that directory for reuse. Build commands
use `scripts/with-build-scratch`, which allocates and removes one owned `.tmp`
child after the foreground command exits, including failure and trapped signals.
Tests and recordings inherit the platform's native temporary-directory defaults.
The cleanup patch closes and waits for the browser and ttyd before removing its
owned profile and captures, including early errors and cancellation. Yazi's
launcher separately owns and removes its native temporary cache, state, and
runtime socket directory through Yazi's XDG environment settings.
If shutdown cannot be confirmed, the recorder reports an error and preserves
the captures for investigation.

## Build the recorder

1. Start from the repository root in a dedicated Bash shell. Create a fresh cache
   directory so repeated or concurrent builds never patch another build's sources. Keep
   `recorder_dir` set for the remaining steps; in a later shell set it to the
   absolute path printed here to reuse this recorder.

```sh
set -euo pipefail
root="$PWD"
mkdir -p "$root/.cache"
recorder_dir=$(mktemp -d "$root/.cache/demo-recorder.XXXXXXXX")
printf '%s\n' "$recorder_dir"
mkdir "$recorder_dir/vhs" "$recorder_dir/ttyd" "$recorder_dir/bin"
curl -fsSL https://codeload.github.com/charmbracelet/vhs/tar.gz/443981b2c125c35050f9fe8de15b660a9653bc84 -o "$recorder_dir/vhs.tar.gz"
curl -fsSL https://codeload.github.com/tsl0922/ttyd/tar.gz/2922cb89f518bae4d0fcf4d757a7419638fc71fc -o "$recorder_dir/ttyd.tar.gz"
printf '%s  %s\n' a11d1a487e92c55134821a48be26265c0e2d9f09d82b9e6dc8d68dce4430cbc3 "$recorder_dir/vhs.tar.gz" c9d926236ae429e61927eabf5a3c6b03f48be5e8c4c414ee51952b9061bbc835 "$recorder_dir/ttyd.tar.gz" | shasum -a 256 --check
tar -xzf "$recorder_dir/vhs.tar.gz" --strip-components=1 -C "$recorder_dir/vhs"
tar -xzf "$recorder_dir/ttyd.tar.gz" --strip-components=1 -C "$recorder_dir/ttyd"
patch -p1 -d "$recorder_dir/vhs" < demos/recorder/vhs-screen.patch
patch -p1 -d "$recorder_dir/vhs" < demos/recorder/vhs-cleanup.patch
patch -p1 -d "$recorder_dir/ttyd" < demos/recorder/ttyd-kitty.patch
cp demos/recorder/bun.lock "$recorder_dir/ttyd/html/bun.lock"
```

2. Fetch the actual upstream PNG used by the encoding tests. The source archive
   contains a Git LFS pointer. Verify its contents before running the tests.

```sh
curl -fsSL https://media.githubusercontent.com/media/charmbracelet/vhs/443981b2c125c35050f9fe8de15b660a9653bc84/examples/demo.png -o "$recorder_dir/vhs/examples/demo.png"
printf '%s  %s\n' dba734975fb549ff46ed4329bae2e551b2560a708dce6273b654ffc9da4266f5 "$recorder_dir/vhs/examples/demo.png" | shasum -a 256 --check
```

3. Build the terminal frontend, then test and build the recorder against it.
   Run each block only after the previous one succeeds. Do not export a shared
   `TMPDIR` or `GOTMPDIR` for this shell.

```sh
(
  set -eu
  cd "$recorder_dir/ttyd/html"
  "$root/scripts/with-build-scratch" bun install --ignore-scripts --frozen-lockfile
  "$root/scripts/with-build-scratch" bun x tsc --noEmit
  "$root/scripts/with-build-scratch" bun run inline
)
(
  set -eu
  cd "$recorder_dir/vhs"
  VHS_SCREEN_CAPTURE=true VHS_TTYD_INDEX="$recorder_dir/ttyd/html/dist/inline.html" go test -race ./...
  "$root/scripts/with-build-scratch" go vet ./...
  "$root/scripts/with-build-scratch" go build -trimpath -ldflags '-X main.Version=pr719-443981b-keycaps' -o "$recorder_dir/bin/vhs-captions-kitty" .
)
```

The frontend uses ttyd's own inline build. The pinned legacy `xterm` package
satisfies trzsz's declared types; the live terminal uses `@xterm/xterm`.
The frontend patch maps ttyd's existing Yarn dependency patch to Bun's native
`patchedDependencies`, preserving the upstream zmodem correction during install.
Upstream license notices accompany the patches in [demos/recorder](../../../demos/recorder).

## Render and verify

1. Validate and render from the repository root. This deliberately replaces
   `assets/demo.gif`; use `-o /absolute/path/to/another.gif` for an independent
   recording and inspect that same path with `ffprobe`. Concurrent recordings
   must choose different output paths.

```sh
test -r demos/yazi.tape
"$recorder_dir/bin/vhs-captions-kitty" validate demos/yazi.tape
VHS_PUBLISH=false VHS_SCREEN_CAPTURE=true VHS_KEYCAPS=true VHS_TTYD_INDEX="$recorder_dir/ttyd/html/dist/inline.html" "$recorder_dir/bin/vhs-captions-kitty" demos/yazi.tape
ffprobe -v error -show_entries stream=width,height,nb_frames:format=duration,size -of json assets/demo.gif
```

The recording shows Signal bar, Layered badge, and Bordered card layouts;
red/navy/teal backgrounds; and border removal/restoration. Screen waits require
the child viewport to change between 98×21 and 100×23. Startup and teardown are
hidden, and Yazi stays on the sample preview throughout. Four keycaps sit in the
bottom-right corner and clear after 1.5 seconds of inactivity with no held keys.
Browser margins are relative to the captured terminal screen; the GIF also has
18 pixels of outer padding. The tape sends Ctrl+B as a native chord and types
each digit after it.

2. Inspect representative GIF frames after rendering, including a visible key,
both border states, and the final Signal bar. Font or browser changes can affect
geometry, glyph coverage, and capture timing even when tape parsing succeeds.
The original recording environment is macOS arm64. The complete tape and
cancellation cleanup also run on Linux amd64 with fallback fonts, but missing
Menlo/Maple glyphs prevent that output from being a visual replacement.

3. Keep the selected recorder cache while it has consumers. When retiring it,
   stop those consumers and remove only that exact `recorder_dir`. Never remove
   `.tmp`, `.cache`, or another recording's directory to clean this workflow.
