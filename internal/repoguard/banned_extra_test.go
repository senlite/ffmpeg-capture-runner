// SPDX-License-Identifier: MIT

package repoguard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The private extra list arrives at CI time in BANNED_WORDS_EXTRA (one
// extended regex per line). These tests use made-up words only.

const extraWord = "zq" + "xv widget"

func runBannedScript(t *testing.T, root, extra string, set bool) (string, error) {
	t.Helper()
	sh := findBash()
	if sh == "" {
		t.Skip("bash is not available")
	}
	cmd := exec.Command(sh, "scripts/banned-words.sh")
	cmd.Dir = root
	env := []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "BANNED_WORDS_EXTRA=") {
			env = append(env, kv)
		}
	}
	if set {
		env = append(env, "BANNED_WORDS_EXTRA="+extra)
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func plantedTree(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	mustGitInit(t, root)
	copyBannedScript(t, root)
	if err := os.WriteFile(filepath.Join(root, "note.txt"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBannedWordsExtraListFromEnvironment(t *testing.T) {
	root := plantedTree(t, "a ZQXV-Widget here\n")
	out, err := runBannedScript(t, root, "zq[x]v[ _-]*widget\r\n\nother[w]ord", true)
	if err == nil {
		t.Fatalf("extra pattern should fail the check, output=%s", out)
	}
	if !strings.Contains(out, "note.txt:1") {
		t.Fatalf("output should name the file and line, got %s", out)
	}
	if strings.Contains(strings.ToLower(out), "widget") {
		t.Fatalf("output must not echo the matched text, got %s", out)
	}
}

func TestBannedWordsSkipsExtraListWhenUnset(t *testing.T) {
	root := plantedTree(t, extraWord+"\n")
	for _, tc := range []struct {
		name string
		val  string
		set  bool
	}{{"unset", "", false}, {"empty", "", true}} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runBannedScript(t, root, tc.val, tc.set)
			if err != nil {
				t.Fatalf("check should pass without the extra list: %v\n%s", err, out)
			}
			if !strings.Contains(out, "BANNED_WORDS_EXTRA not set") {
				t.Fatalf("output should say the extra list was skipped, got %s", out)
			}
		})
	}
}

func TestBannedWordsDoesNotEchoPublicMatches(t *testing.T) {
	word := "medi" + "cal"
	root := plantedTree(t, "x "+word+" y\n")
	out, err := runBannedScript(t, root, "", false)
	if err == nil {
		t.Fatalf("planted word should fail, output=%s", out)
	}
	if strings.Contains(strings.ToLower(out), word) {
		t.Fatalf("output must not echo the matched text, got %s", out)
	}
}

func TestBannedWordsRequiresExtraListWhenAsked(t *testing.T) {
	root := plantedTree(t, "video capture\n")
	t.Setenv("BANNED_WORDS_REQUIRE_EXTRA", "1")
	out, err := runBannedScript(t, root, "", false)
	if err == nil {
		t.Fatalf("a required but unset extra list must fail, output=%s", out)
	}
	if !strings.Contains(out, "BANNED_WORDS_EXTRA is required") {
		t.Fatalf("output should explain the failure, got %s", out)
	}
	out, err = runBannedScript(t, root, "zq[x]v", true)
	if err != nil {
		t.Fatalf("a required and set extra list should pass a clean tree: %v\n%s", err, out)
	}
}

func TestCIRequiresExtraListOnlyInThisRepository(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		"BANNED_WORDS_REQUIRE_EXTRA: ${{ github.repository == 'senlite/ffmpeg-capture-runner' && (github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository) && '1' || '' }}",
		"BANNED_WORDS_EXTRA: ${{ secrets.BANNED_WORDS_EXTRA }}",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("ci.yml is missing %s", want)
		}
	}
	// The other jobs must not wait on the banned-words job, so they still
	// report their own result while the secret is missing.
	if strings.Contains(text, "needs: banned-words") {
		t.Fatal("ci.yml jobs must not depend on the banned-words job")
	}
}
