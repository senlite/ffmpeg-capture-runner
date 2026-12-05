// SPDX-License-Identifier: MIT

package repoguard_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCIMatrixCoversTwoSystemsAndTwoSuites(t *testing.T) {
	path := filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		"ubuntu-latest",
		"windows-latest",
		"\n  unit:",
		"\n  integration:",
		"-tags integration",
		"CGO_ENABLED",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("ci.yml missing %q", want)
		}
	}
}
