// SPDX-License-Identifier: MIT

package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestZip(t *testing.T, entries map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "build.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range entries {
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
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractZipBinsRejectsUnsafeEntryNames(t *testing.T) {
	for _, name := range []string{
		"../ffmpeg.exe",
		"pkg/../../ffmpeg.exe",
		"/abs/bin/ffmpeg.exe",
		`..\ffmpeg.exe`,
		`C:\bin\ffmpeg.exe`,
	} {
		t.Run(name, func(t *testing.T) {
			archive := writeTestZip(t, map[string]string{name: "x"})
			dest := t.TempDir()
			if err := extractZipBins(archive, dest); err == nil {
				t.Fatalf("extractZipBins accepted unsafe entry %q", name)
			}
			entries, _ := os.ReadDir(dest)
			if len(entries) != 0 {
				t.Fatalf("files written for unsafe entry %q: %v", name, entries)
			}
		})
	}
}

func TestExtractZipBinsWritesOnlyBinariesIntoDest(t *testing.T) {
	archive := writeTestZip(t, map[string]string{
		"pkg/bin/ffmpeg.exe":  "bin",
		"pkg/bin/ffprobe.exe": "probe",
		"pkg/doc/readme.txt":  "doc",
	})
	dest := t.TempDir()
	if err := extractZipBins(archive, dest); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"ffmpeg.exe": "bin", "ffprobe.exe": "probe"} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "readme.txt")); err == nil {
		t.Fatal("non-binary entry was extracted")
	}
}

func TestSafeDestPathStaysInsideDest(t *testing.T) {
	dest := t.TempDir()
	for _, name := range []string{
		"..",
		"../ffmpeg.exe",
		"pkg/../../ffmpeg.exe",
		"/abs/bin/ffmpeg.exe",
		`..\ffmpeg.exe`,
		`C:\bin\ffmpeg.exe`,
		"",
	} {
		if got, err := safeDestPath(dest, name); err == nil {
			t.Errorf("safeDestPath(%q) = %q, want an error", name, got)
		}
	}
	got, err := safeDestPath(dest, "pkg/bin/ffmpeg.exe")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dest, "ffmpeg.exe"); got != want {
		t.Fatalf("safeDestPath = %q, want %q", got, want)
	}
}

func TestWriteBinRejectsUnsafeNames(t *testing.T) {
	parent := t.TempDir()
	dest := filepath.Join(parent, "dest")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../ffmpeg", "pkg/../../ffmpeg", "/abs/ffmpeg", `..\ffmpeg`, `C:\ffmpeg`, ""} {
		if err := writeBin(dest, name, strings.NewReader("x")); err == nil {
			t.Errorf("writeBin accepted unsafe name %q", name)
		}
	}
	if _, err := os.Stat(filepath.Join(parent, "ffmpeg")); err == nil {
		t.Fatal("writeBin wrote outside dest")
	}
	if err := writeBin(dest, "pkg/bin/ffmpeg", strings.NewReader("ok")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "ffmpeg"))
	if err != nil || string(got) != "ok" {
		t.Fatalf("ffmpeg = %q, %v", got, err)
	}
}

func TestCopyBinsFromTreeUsesSafeDestPaths(t *testing.T) {
	tree := t.TempDir()
	for name, body := range map[string]string{
		"pkg/bin/ffmpeg":  "bin",
		"pkg/bin/ffprobe": "probe",
		"pkg/doc/readme":  "doc",
	} {
		p := filepath.Join(tree, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dest := t.TempDir()
	if err := copyBinsFromTree(tree, dest); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"ffmpeg": "bin", "ffprobe": "probe"} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v", name, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "readme")); err == nil {
		t.Fatal("non-binary file was copied")
	}
}

func TestCopyBinsFromTreeRejectsSymlinkedBinary(t *testing.T) {
	tree := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(tree, "ffmpeg")); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	dest := t.TempDir()
	if err := copyBinsFromTree(tree, dest); err == nil {
		t.Fatal("a symlinked binary must be rejected")
	}
	if _, err := os.Stat(filepath.Join(dest, "ffmpeg")); err == nil {
		t.Fatal("symlink target was copied into dest")
	}
}
