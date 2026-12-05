// SPDX-License-Identifier: MIT

package repoguard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/senlite/ffmpeg-capture-runner/internal/repoguard"
)

func TestBannedWordsRejectsPlantedFile(t *testing.T) {
	root := t.TempDir()
	mustGitInit(t, root)
	copyBannedScript(t, root)
	word := "medi" + "cal"
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte(word+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := repoguard.RunBannedWords(root); err == nil {
		t.Fatal("planted file should fail the banned-words check")
	}
}

func TestBannedWordsPassesCleanTree(t *testing.T) {
	root := t.TempDir()
	mustGitInit(t, root)
	copyBannedScript(t, root)
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("video capture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := repoguard.RunBannedWords(root); err != nil {
		t.Fatal(err)
	}
}

func TestCgoViolationDetected(t *testing.T) {
	dir := t.TempDir()
	body := "package p\n\n" + "imp" + "ort " + "\"C\"\n"
	path := filepath.Join(dir, "p.go")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	hits, err := repoguard.CgoViolations(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hits = %v", hits)
	}
}

func TestBindingModuleDetected(t *testing.T) {
	src := "module example.com/x\n\ngo 1.23\n\nrequire github.com/giorgisio/goav v0.1.0\n"
	hits := repoguard.BindingViolations([]byte(src))
	if len(hits) != 1 || !strings.Contains(hits[0], "goav") {
		t.Fatalf("hits = %v", hits)
	}
	libav := "module example.com/x\n\ngo 1.23\n\nrequire github.com/example/libav v0.1.0\n"
	if hits = repoguard.BindingViolations([]byte(libav)); len(hits) != 1 {
		t.Fatalf("libav hits = %v", hits)
	}
	if hits = repoguard.BindingViolations([]byte("module example.com/x\n\ngo 1.23\n")); len(hits) != 0 {
		t.Fatalf("clean hits = %v", hits)
	}
}

func TestSPDXMissingAndPresent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bare.go"), []byte("package bare\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ok := "//go:build tools\n\n// SPDX-License-Identifier: MIT\n\npackage ok\n"
	if err := os.WriteFile(filepath.Join(dir, "ok.go"), []byte(ok), 0o644); err != nil {
		t.Fatal(err)
	}
	hits, err := repoguard.SPDXViolations(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || !strings.HasSuffix(hits[0], "bare.go") {
		t.Fatalf("hits = %v", hits)
	}
}

func TestListenSymbolParser(t *testing.T) {
	sample := "401000 T net.Listen\n401100 T net.Listener\n401200 T net/http.ListenAndServe\n"
	hits := repoguard.ListenSymbols(sample)
	if len(hits) != 2 {
		t.Fatalf("hits = %v", hits)
	}
}

func TestListenBinaryIsDetected(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/listenbad\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "package main\nimport \"net\"\nfunc main() {\n ln, err := net.Listen(\"tcp\", \"127.0.0.1:0\")\n if err != nil { panic(err) }\n _ = ln.Close()\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "bad.exe")
	cmd := exec.Command("go", "build", "-o", exe, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	hits, err := repoguard.ListenSymbolsInBinary(exe)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("expected listen symbols in the probe binary")
	}
}

func TestTestSourceOverlap(t *testing.T) {
	hits := repoguard.TestSourceViolations([]string{"doc.go", "keep.go"}, []string{"doc.go"})
	if len(hits) != 1 || hits[0] != "doc.go" {
		t.Fatalf("hits = %v", hits)
	}
	if hits = repoguard.TestSourceViolations([]string{"keep.go"}, []string{"doc.go"}); len(hits) != 0 {
		t.Fatalf("clean hits = %v", hits)
	}
	if !repoguard.DepsIncludeTestSource([]string{"github.com/senlite/ffmpeg-capture-runner/internal/testsource"}) {
		t.Fatal("expected dependency hit")
	}
	if repoguard.DepsIncludeTestSource([]string{"fmt", "os"}) {
		t.Fatal("unexpected dependency hit")
	}
}

func TestWorkflowCGORequired(t *testing.T) {
	dir := t.TempDir()
	wf := filepath.Join(dir, ".github", "workflows")
	if err := os.MkdirAll(wf, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "jobs:\n  go:\n    steps:\n      - run: go test ./...\n"
	if err := os.WriteFile(filepath.Join(wf, "bad.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	hits, err := repoguard.WorkflowCGOViolations(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("hits = %v", hits)
	}
}

func TestRepoGuardsPass(t *testing.T) {
	if err := repoguard.CheckRepo(repoRoot(t)); err != nil {
		t.Fatal(err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func mustGitInit(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func copyBannedScript(t *testing.T, root string) {
	t.Helper()
	src := filepath.Join(repoRoot(t), "scripts", "banned-words.sh")
	body, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	dstDir := filepath.Join(root, "scripts")
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dstDir, "banned-words.sh"), body, 0o644); err != nil {
		t.Fatal(err)
	}
}
