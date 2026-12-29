package main

import (
	"fmt"
	"io/fs"
	"strings"
)

// printLicenses prints the third-party license texts embedded at build time.
func printLicenses() {
	if !licensesEmbedded {
		fmt.Println("This build does not include third-party license texts.")
		fmt.Println("Build with `task build` (or `task licenses` and `go build -tags embedlicenses`) to include them.")
		return
	}

	_ = fs.WalkDir(licensesFS, "licenses", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(licensesFS, path)
		if err != nil {
			return err
		}
		fmt.Printf("===== %s =====\n%s\n\n", strings.TrimPrefix(path, "licenses/"), data)
		return nil
	})
}
