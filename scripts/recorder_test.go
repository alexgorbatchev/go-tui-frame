package scripts

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRecorderStateLifetime(t *testing.T) {
	data, err := os.ReadFile("../demos/recorder/run-yazi")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "run-yazi")
	if err := os.WriteFile(script, data, 0600); err != nil {
		t.Fatal(err)
	}
	// The actual launcher runs a foreground process that keeps using state after
	// signalling its parent. Each parallel invocation must retain only its own
	// state until that consumer finishes, then remove it on success or failure.
	probe := `#!/usr/bin/env bash
set -eu
test "$1" = -- && test "$2" = yazi
test "$YAZI_CONFIG_HOME" = "$PWD/demos/yazi"
test "${TMPDIR:-}" = "$EXPECTED_TMPDIR"
test -z "${NO_COLOR+x}"
test "$XDG_RUNTIME_DIR" = "${XDG_CACHE_HOME%/cache}"
mkdir -p "$XDG_CACHE_HOME" "$XDG_STATE_HOME"
printf '%s\n' "${XDG_CACHE_HOME%/cache}"
if test "$STATUS" -gt 128; then kill -"$((STATUS-128))" "$PPID"; fi
sleep 0.05
printf retained > "$XDG_CACHE_HOME/cache"
printf retained > "$XDG_STATE_HOME/state"
printf retained > "$XDG_RUNTIME_DIR/runtime"
printf finished > "$MARKER"
if test "$STATUS" -gt 128; then exit 0; fi
exit "$STATUS"
`
	if err := os.WriteFile(filepath.Join(root, "bin/tui-frame"), []byte(probe), 0700); err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{0, 7, 129, 130, 143} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()
			marker := filepath.Join(t.TempDir(), "finished")
			cmd := exec.Command("bash", script)
			cmd.Dir = root
			cmd.Env = append(os.Environ(), "NO_COLOR=1", "STATUS="+strconv.Itoa(status), "MARKER="+marker, "EXPECTED_TMPDIR="+os.Getenv("TMPDIR"))
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if status == 0 && err != nil || status != 0 && (!errors.As(err, &exit) || exit.ExitCode() != status) {
				t.Fatalf("status %d: %v: %s", status, err, out)
			}
			path := strings.TrimSpace(string(out))
			parent, err := filepath.EvalSymlinks(filepath.Dir(path))
			if err != nil {
				t.Fatal(err)
			}
			native, err := filepath.EvalSymlinks(os.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if parent != native || !strings.HasPrefix(filepath.Base(path), "tui-frame-yazi.") {
				t.Fatalf("runtime state escaped native temp: %q", path)
			}
			if _, err := os.Stat(marker); err != nil {
				t.Fatalf("consumer did not finish: %v", err)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("state survived exit: %v", err)
			}
		})
	}
}
