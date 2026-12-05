// SPDX-License-Identifier: MIT

package main

import (
	"archive/zip"
	"os"
	"path/filepath"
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
