// SPDX-License-Identifier: MIT

// Command fetchffmpeg downloads the pinned ffmpeg build and checks its SHA-256
// before writing anything into the destination directory.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	lockPath, dest, platform, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := fetch(lockPath, dest, platform); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseArgs(args []string) (lockPath, dest, platform string, err error) {
	lockPath = "packaging/ffmpeg.lock.json"
	dest = filepath.Join("tools", "ffmpeg")
	for i := 0; i < len(args); i++ {
		if i+1 >= len(args) {
			return "", "", "", fmt.Errorf("missing value for %s", args[i])
		}
		switch args[i] {
		case "--lock", "-lock":
			lockPath = args[i+1]
		case "--dest", "-dest":
			dest = args[i+1]
		case "--platform", "-platform":
			platform = args[i+1]
		default:
			return "", "", "", fmt.Errorf("unknown argument %s", args[i])
		}
		i++
	}
	if platform == "" {
		platform = defaultPlatform()
	}
	return lockPath, dest, platform, nil
}

func defaultPlatform() string {
	return runtime.GOOS + "-" + runtime.GOARCH
}

func fetch(lockPath, dest, platform string) error {
	body, err := os.ReadFile(lockPath)
	if err != nil {
		return err
	}
	var lock lockFile
	if err := json.Unmarshal(body, &lock); err != nil {
		return err
	}
	spec, ok := lock.Builds[platform]
	if !ok {
		return fmt.Errorf("lock has no build for %s", platform)
	}
	if spec.URL == "" || spec.SHA256 == "" {
		return fmt.Errorf("lock entry for %s is missing url or sha256", platform)
	}

	tmp, err := os.CreateTemp("", "ffcr-ffmpeg-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	req, err := http.NewRequest(http.MethodGet, spec.URL, nil)
	if err != nil {
		tmp.Close()
		return err
	}
	req.Header.Set("User-Agent", "ffcr-fetch")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		tmp.Close()
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		tmp.Close()
		return fmt.Errorf("download %s: %s", spec.URL, resp.Status)
	}
	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, sum), resp.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	got := hex.EncodeToString(sum.Sum(nil))
	if !strings.EqualFold(got, spec.SHA256) {
		return fmt.Errorf("checksum mismatch: got %s want %s", got, spec.SHA256)
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	switch spec.Archive {
	case "zip", "":
		if err := extractZipBins(tmpName, dest); err != nil {
			return err
		}
	case "tar.xz":
		if err := extractTarXZBins(tmpName, dest); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported archive %s", spec.Archive)
	}
	fmt.Printf("fetched %s to %s\n", platform, dest)
	return nil
}

func extractZipBins(archive, dest string) error {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()
	found := 0
	for _, f := range r.File {
		if strings.Contains(f.Name, "..") {
			return fmt.Errorf("unsafe archive entry %q", f.Name)
		}
		outPath, err := safeDestPath(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() || !isBinName(filepath.Base(outPath)) {
			continue
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		err = writeBin(dest, f.Name, src)
		src.Close()
		if err != nil {
			return err
		}
		found++
	}
	if found == 0 {
		return fmt.Errorf("archive has no ffmpeg binary")
	}
	return nil
}

func extractTarXZBins(archive, dest string) error {
	tmp, err := os.MkdirTemp("", "ffcr-tar")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	cmd := exec.Command("tar", "-xJf", archive, "-C", tmp)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("tar: %w\n%s", err, out)
	}
	return copyBinsFromTree(tmp, dest)
}

// copyBinsFromTree copies the ffmpeg and ffprobe binaries found anywhere in
// tree into dest. Every output path goes through safeDestPath, and only
// regular files are accepted (a symlinked binary is an error).
func copyBinsFromTree(tree, dest string) error {
	found := 0
	err := filepath.WalkDir(tree, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !isBinName(d.Name()) {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("archive entry %s is not a regular file", d.Name())
		}
		rel, err := filepath.Rel(tree, p)
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		if err := writeBin(dest, filepath.ToSlash(rel), src); err != nil {
			return err
		}
		found++
		return nil
	})
	if err != nil {
		return err
	}
	if found == 0 {
		return fmt.Errorf("archive has no ffmpeg binary")
	}
	return nil
}

// writeBin writes src to the safe destination path for the archive entry
// name (see safeDestPath).
func writeBin(dest, name string, src io.Reader) error {
	outPath, err := safeDestPath(dest, name)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(outPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, src)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// checkEntryName rejects archive entry names that could resolve outside the
// destination directory: absolute paths, drive letters, backslashes and ..
// segments.
func checkEntryName(name string) error {
	if name == "" || strings.ContainsAny(name, "\\:") || strings.HasPrefix(name, "/") {
		return fmt.Errorf("unsafe archive entry %q", name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return fmt.Errorf("unsafe archive entry %q", name)
		}
	}
	return nil
}

// safeDestPath maps an archive entry to dest/<base name>. It rejects unsafe
// names (see checkEntryName) and any result that is not directly inside dest.
func safeDestPath(dest, name string) (string, error) {
	if err := checkEntryName(name); err != nil {
		return "", err
	}
	base := path.Base(name)
	if base == "." || base == "/" || base == ".." {
		return "", fmt.Errorf("unsafe archive entry %q", name)
	}
	out := filepath.Join(dest, base)
	rel, err := filepath.Rel(dest, out)
	if err != nil || rel != base || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("archive entry %q resolves outside %s", name, dest)
	}
	return out, nil
}

func isBinName(name string) bool {
	switch strings.ToLower(name) {
	case "ffmpeg", "ffmpeg.exe", "ffprobe", "ffprobe.exe":
		return true
	default:
		return false
	}
}

type lockFile struct {
	Builds map[string]buildSpec `json:"builds"`
}

type buildSpec struct {
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Archive string `json:"archive"`
}
