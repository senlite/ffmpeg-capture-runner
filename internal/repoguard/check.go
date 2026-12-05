// SPDX-License-Identifier: MIT

// Package repoguard checks the repository rules that CI enforces:
// banned words, no cgo, no FFmpeg binding modules, SPDX headers,
// no listen symbols in the release binary, and the testsource tag
// staying out of release builds.
package repoguard

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// RunBannedWords runs scripts/banned-words.sh in root.
// It returns an error when the script exits non-zero.
func RunBannedWords(root string) error {
	bash, err := findBash()
	if err != nil {
		return err
	}
	// A relative path keeps Git Bash from treating backslashes as escapes.
	cmd := exec.Command(bash, "scripts/banned-words.sh")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("banned-words check failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// CgoViolations lists Go files under root that use cgo.
func CgoViolations(root string) ([]string, error) {
	var hits []string
	err := walkSource(root, func(path string) error {
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if importC.Match(body) || cgoDirective.Match(body) {
			hits = append(hits, path)
		}
		return nil
	})
	return hits, err
}

// BindingViolations lists go.mod lines that require an FFmpeg binding module.
func BindingViolations(goMod []byte) []string {
	var hits []string
	for _, line := range strings.Split(string(goMod), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "//") {
			continue
		}
		if bindingModule.MatchString(trim) {
			hits = append(hits, trim)
		}
	}
	return hits
}

// SPDXViolations lists Go, shell and PowerShell files missing an MIT SPDX header.
func SPDXViolations(root string) ([]string, error) {
	var hits []string
	err := walkSource(root, func(path string) error {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".go", ".sh", ".ps1":
		default:
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		head := body
		if len(head) > 400 {
			head = head[:400]
		}
		if !bytes.Contains(head, []byte("SPDX-License-Identifier: MIT")) {
			hits = append(hits, path)
		}
		return nil
	})
	return hits, err
}

// ListenSymbols returns listen or HTTP server symbols in nm output.
func ListenSymbols(nmText string) []string {
	var hits []string
	for _, line := range strings.Split(nmText, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		sym := fields[len(fields)-1]
		if isListenSymbol(sym) {
			hits = append(hits, sym)
		}
	}
	return hits
}

// ListenSymbolsInBinary runs go tool nm and returns listen symbols.
func ListenSymbolsInBinary(path string) ([]string, error) {
	cmd := exec.Command("go", "tool", "nm", path)
	out, err := cmd.CombinedOutput()
	if err != nil && !bytes.Contains(out, []byte("net.")) && !bytes.Contains(out, []byte("main.")) {
		return nil, fmt.Errorf("go tool nm: %w\n%s", err, out)
	}
	return ListenSymbols(string(out)), nil
}

// TestSourceViolations returns tagged files that also appear in a default build list.
func TestSourceViolations(defaultFiles, taggedFiles []string) []string {
	inDefault := map[string]bool{}
	for _, name := range defaultFiles {
		inDefault[name] = true
	}
	var hits []string
	for _, name := range taggedFiles {
		if inDefault[name] {
			hits = append(hits, name)
		}
	}
	return hits
}

// DepsIncludeTestSource reports whether a release dependency list pulls in the testsource package.
func DepsIncludeTestSource(deps []string) bool {
	for _, dep := range deps {
		if dep == "github.com/senlite/ffmpeg-capture-runner/internal/testsource" || strings.HasSuffix(dep, "/internal/testsource") {
			return true
		}
	}
	return false
}

// WorkflowCGOViolations lists workflow files that run the Go tool without CGO_ENABLED.
func WorkflowCGOViolations(root string) ([]string, error) {
	dir := filepath.Join(root, ".github", "workflows")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var hits []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".yml" && ext != ".yaml" {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		text := string(body)
		if goToolUse.MatchString(text) && !strings.Contains(text, "CGO_ENABLED") {
			hits = append(hits, name)
		}
	}
	return hits, nil
}

// CheckRepo runs every guard against the repository at root.
func CheckRepo(root string) error {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	if err := RunBannedWords(root); err != nil {
		add("%s", err.Error())
	}
	if hits, err := CgoViolations(root); err != nil {
		add("cgo scan: %s", err.Error())
	} else if len(hits) > 0 {
		add("cgo is not allowed: %s", strings.Join(hits, ", "))
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		add("read go.mod: %s", err.Error())
	} else if hits := BindingViolations(mod); len(hits) > 0 {
		add("FFmpeg binding module: %s", strings.Join(hits, "; "))
	}
	if hits, err := SPDXViolations(root); err != nil {
		add("spdx scan: %s", err.Error())
	} else if len(hits) > 0 {
		add("missing SPDX MIT header: %s", strings.Join(hits, ", "))
	}
	if hits, err := WorkflowCGOViolations(root); err != nil {
		add("workflow scan: %s", err.Error())
	} else if len(hits) > 0 {
		add("workflow runs go without CGO_ENABLED: %s", strings.Join(hits, ", "))
	}
	if hits, err := releaseListenSymbols(root); err != nil {
		add("listen scan: %s", err.Error())
	} else if len(hits) > 0 {
		add("release binary has listen symbols: %s", strings.Join(hits, ", "))
	}
	if hits, err := releaseTestSource(root); err != nil {
		add("testsource scan: %s", err.Error())
	} else if len(hits) > 0 {
		add("testsource is in the release build: %s", strings.Join(hits, ", "))
	}

	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "\n"))
	}
	return nil
}

func releaseListenSymbols(root string) ([]string, error) {
	tmp, err := os.MkdirTemp("", "ffcr-guard")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	exe := filepath.Join(tmp, "ffcr.exe")
	cmd := exec.Command("go", "build", "-o", exe, "./cmd/ffcr")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("build ffcr: %w\n%s", err, out)
	}
	return ListenSymbolsInBinary(exe)
}

func releaseTestSource(root string) ([]string, error) {
	list := exec.Command("go", "list", "-f", "{{.Dir}}|{{join .GoFiles \",\"}}", "./...")
	list.Dir = root
	list.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := list.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go list: %w\n%s", err, out)
	}
	var hits []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		dir, files, ok := strings.Cut(line, "|")
		if !ok {
			continue
		}
		var defaults []string
		if files != "" {
			defaults = strings.Split(files, ",")
		}
		tagged, err := taggedGoFiles(dir)
		if err != nil {
			return nil, err
		}
		for _, name := range TestSourceViolations(defaults, tagged) {
			hits = append(hits, filepath.Join(dir, name))
		}
	}

	depsCmd := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}}", "./cmd/ffcr")
	depsCmd.Dir = root
	depsCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	depOut, err := depsCmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go list -deps: %w\n%s", err, depOut)
	}
	var deps []string
	for _, line := range strings.Split(strings.TrimSpace(string(depOut)), "\n") {
		if line != "" {
			deps = append(deps, line)
		}
	}
	if DepsIncludeTestSource(deps) {
		hits = append(hits, "internal/testsource imported by cmd/ffcr")
	}
	return hits, nil
}

func taggedGoFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		if hasTestSourceTag(body) {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func hasTestSourceTag(body []byte) bool {
	lines := strings.Split(string(body), "\n")
	limit := len(lines)
	if limit > 12 {
		limit = 12
	}
	for _, line := range lines[:limit] {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "//go:build") || strings.HasPrefix(trim, "// +build") {
			if strings.Contains(trim, "testsource") {
				return true
			}
		}
	}
	return false
}

func isListenSymbol(sym string) bool {
	if strings.HasPrefix(sym, "net/http.(*Server)") {
		return true
	}
	if strings.HasPrefix(sym, "net/http.ListenAndServe") || strings.HasPrefix(sym, "net/http.Serve") {
		return true
	}
	if strings.HasPrefix(sym, "net.Listen") && !strings.HasPrefix(sym, "net.Listener") {
		return true
	}
	return false
}

func walkSource(root string, fn func(path string) error) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == "vendor" {
				return filepath.SkipDir
			}
			if base == "ffmpeg" && filepath.Base(filepath.Dir(path)) == "tools" {
				return filepath.SkipDir
			}
			return nil
		}
		return fn(path)
	})
}

func findBash() (string, error) {
	if p, err := exec.LookPath("bash"); err == nil {
		return p, nil
	}
	candidates := []string{
		`C:\Program Files\Git\bin\bash.exe`,
		`C:\Program Files\Git\usr\bin\bash.exe`,
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("bash not found")
}

var (
	importC       = regexp.MustCompile(`(?m)(?:^\s*import\s+"C"\s*$|^\s*"C"\s*$)`)
	cgoDirective  = regexp.MustCompile(`(?m)^\s*#cgo\b`)
	bindingModule = regexp.MustCompile(`(?i)(^|/)(goav|go-libav|libav|libswscale|libswresample|libx264|libx265)(/|\s|$)`)
	goToolUse     = regexp.MustCompile(`(?m)\bgo (test|build|vet|run)\b`)
)
