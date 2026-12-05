// SPDX-License-Identifier: MIT

package repoguard_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFetchScriptRejectsBadChecksum(t *testing.T) {
	url := serveZip(t, sampleZip(t))
	lock := writeFetchLock(t, url, strings.Repeat("ab", 32))
	for _, runner := range fetchRunners(t) {
		t.Run(runner.name, func(t *testing.T) {
			dest := t.TempDir()
			out, err := runner.run(lock, dest)
			if err == nil {
				t.Fatalf("expected checksum failure, output=%s", out)
			}
			if !strings.Contains(strings.ToLower(out), "checksum") {
				t.Fatalf("output = %s", out)
			}
			if _, statErr := os.Stat(filepath.Join(dest, "ffmpeg.exe")); statErr == nil {
				t.Fatal("ffmpeg.exe was written after a checksum mismatch")
			}
		})
	}
}

func TestFetchScriptInstallsWhenChecksumMatches(t *testing.T) {
	payload := sampleZip(t)
	sum := sha256.Sum256(payload)
	url := serveZip(t, payload)
	lock := writeFetchLock(t, url, hex.EncodeToString(sum[:]))
	for _, runner := range fetchRunners(t) {
		t.Run(runner.name, func(t *testing.T) {
			dest := t.TempDir()
			out, err := runner.run(lock, dest)
			if err != nil {
				t.Fatalf("fetch: %v\n%s", err, out)
			}
			got, err := os.ReadFile(filepath.Join(dest, "ffmpeg.exe"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != "ffcr-fake-bin" {
				t.Fatalf("ffmpeg.exe = %q", got)
			}
			probe, err := os.ReadFile(filepath.Join(dest, "ffprobe.exe"))
			if err != nil {
				t.Fatal(err)
			}
			if string(probe) != "ffcr-fake-probe" {
				t.Fatalf("ffprobe.exe = %q", probe)
			}
		})
	}
}

func TestLockFileRecordsPinnedBuild(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "packaging", "ffmpeg.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		"autobuild-2026-12-03-12-48",
		"n8.1.4",
		"ffmpeg-n8.1.4-win64-gpl-8.1.zip",
		"c20a76695d3f14e1a2fb5923782522d58ebda1937ec97c077ae39a5b388aa517",
		"ffmpeg-n8.1.4-linux64-gpl-8.1.tar.xz",
		"e832b4561680cc0980dbeac8f02c6dcdb5a1a5f97ae8f9ea689df280603bc826",
		"https://github.com/FFmpeg/FFmpeg/archive/refs/tags/n8.1.4.tar.gz",
		"accaca88bdcfa2ee534ab8fbd49c8d6ec204067f203e4113e02dc9c8cb8446b0",
		"224a8b0de0cf3828661b4bcfefe6816105f3e3db57205ae595ce09f52ee41171",
		`"repository": "https://github.com/BtbN/FFmpeg-Builds"`,
		"https://github.com/BtbN/FFmpeg-Builds/releases/download/autobuild-2026-12-03-12-48/ffmpeg-n8.1.4-win64-gpl-8.1.zip",
		"https://github.com/BtbN/FFmpeg-Builds/archive/refs/tags/autobuild-2026-12-03-12-48.tar.gz",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("lock file missing %s", want)
		}
	}
}

type fetchRunner struct {
	name string
	run  func(lock, dest string) (string, error)
}

func fetchRunners(t *testing.T) []fetchRunner {
	t.Helper()
	root := repoRoot(t)
	var runners []fetchRunner
	if ps := findPowerShell(); ps != "" {
		runners = append(runners, fetchRunner{
			name: "powershell",
			run: func(lock, dest string) (string, error) {
				script := filepath.Join(root, "scripts", "fetch-ffmpeg.ps1")
				cmd := exec.Command(ps, "-NoProfile", "-File", script, "-Lock", lock, "-Dest", dest, "-Platform", "windows-amd64")
				cmd.Dir = root
				out, err := cmd.CombinedOutput()
				return string(out), err
			},
		})
	} else {
		missingRunner(t, "PowerShell")
	}
	if sh := findBash(); sh != "" {
		runners = append(runners, fetchRunner{
			name: "bash",
			run: func(lock, dest string) (string, error) {
				cmd := exec.Command(sh, "scripts/fetch-ffmpeg.sh", "--lock", bashPath(lock), "--dest", bashPath(dest), "--platform", "windows-amd64")
				cmd.Dir = root
				out, err := cmd.CombinedOutput()
				return string(out), err
			},
		})
	} else {
		missingRunner(t, "bash")
	}
	if len(runners) == 0 {
		t.Skip("neither PowerShell nor bash is available on this local run")
	}
	return runners
}

// missingRunnerFails reports whether a missing script runner must fail the
// test: always on Windows, and wherever CI is set. Only local non-Windows
// runs with CI unset may skip.
func missingRunnerFails(goos, ci string) bool {
	return goos == "windows" || ci != ""
}

func missingRunner(t *testing.T, tool string) {
	t.Helper()
	if missingRunnerFails(runtime.GOOS, os.Getenv("CI")) {
		t.Fatalf("%s is required on Windows and in CI but was not found", tool)
	}
	t.Logf("no %s found; skipping its runner on this local run", tool)
}

// findPowerShell prefers PowerShell 7 (pwsh, present on Linux and Windows CI
// runners) and falls back to Windows PowerShell.
func findPowerShell() string {
	for _, name := range []string{"pwsh", "powershell"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// findBash returns Git Bash on Windows (the bash.exe in System32 is WSL and
// cannot see Windows paths the same way) and bash from PATH elsewhere.
func findBash() string {
	if runtime.GOOS == "windows" {
		for _, p := range []string{
			filepath.Join(os.Getenv("ProgramFiles"), "Git", "bin", "bash.exe"),
			`C:\Program Files\Git\bin\bash.exe`,
		} {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		return ""
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p
	}
	return ""
}

func sampleZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"pkg/bin/ffmpeg.exe":  "ffcr-fake-bin",
		"pkg/bin/ffprobe.exe": "ffcr-fake-probe",
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func serveZip(t *testing.T, payload []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func writeFetchLock(t *testing.T, url, sum string) string {
	t.Helper()
	doc := map[string]any{
		"provider": "BtbN",
		"builds": map[string]any{
			"windows-amd64": map[string]any{
				"release_tag":    "test",
				"ffmpeg_version": "test",
				"asset":          "ffmpeg.zip",
				"url":            url,
				"sha256":         sum,
				"archive":        "zip",
			},
		},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ffmpeg.lock.json")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func bashPath(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}
	vol := filepath.VolumeName(path)
	rest := strings.TrimPrefix(path, vol)
	rest = strings.ReplaceAll(rest, `\`, `/`)
	drive := strings.ToLower(strings.TrimSuffix(vol, ":"))
	return "/" + drive + rest
}

func TestMissingScriptRunnerPolicy(t *testing.T) {
	for _, tc := range []struct {
		goos string
		ci   string
		want bool // true means a missing runner fails the test
	}{
		{"windows", "", true},
		{"windows", "true", true},
		{"linux", "true", true},
		{"darwin", "1", true},
		{"linux", "", false},
		{"darwin", "", false},
	} {
		if got := missingRunnerFails(tc.goos, tc.ci); got != tc.want {
			t.Errorf("missingRunnerFails(%q, CI=%q) = %v, want %v", tc.goos, tc.ci, got, tc.want)
		}
	}
}
