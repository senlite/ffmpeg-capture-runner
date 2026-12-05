// SPDX-License-Identifier: MIT

// Command checkguards runs the repository guards and exits non-zero on a hit.
package main

import (
	"fmt"
	"os"

	"github.com/senlite/ffmpeg-capture-runner/internal/repoguard"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := repoguard.CheckRepo(root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("guards passed")
}
