package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sokel-dev/sokel-plugin-sdk/sokelgen"
)

// siteSub holds the static marketplace page (no build step: it reads the JSON below).
const siteSub = "site"

// runSite writes the published tree, the one directory a static host serves:
//
//	index.html, app.js, …              the marketplace page
//	index.json                         the catalog (platforms read <base>/index.json)
//	advisories.json                    security advisories (platforms read <base>/advisories.json)
//	plugins/<org>/<name>/<files>       each entry's files, as listed in the index (remote installs fetch these)
//	details/<org>/<name>.json          the full manifest as JSON with its doc: the page's detail view
//
// index.json is a build product here, not a file in the repository: two pull requests never conflict on it, and
// what is served is always what the merged entries say.
func runSite(root, out string) error {
	destination, err := siteOutputPath(root, out)
	if err != nil {
		return err
	}
	if _, err := checkSiteOutput(destination); err != nil {
		return err
	}
	idx, mans, err := admit(root)
	if err != nil {
		return err
	}
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	scratch, err := os.MkdirTemp(parent, ".sokel-registry-site-*")
	if err != nil {
		return err
	}
	keepBackup := false
	defer func() {
		if !keepBackup {
			_ = os.RemoveAll(scratch)
		}
	}()

	staged := filepath.Join(scratch, "next")
	if err := writeSite(root, staged, idx, mans); err != nil {
		return err
	}
	keepBackup, err = installSite(staged, destination, filepath.Join(scratch, "previous"))
	if err != nil {
		return err
	}
	fmt.Printf("build-index: wrote the published tree to %s (%d plugins)\n", out, len(idx.Plugins))
	return nil
}

func writeSite(root, out string, idx *index, inputs map[string]*entryInput) error {
	if err := copyDir(filepath.Join(root, siteSub), out); err != nil {
		return fmt.Errorf("failed to copy the page: %w", err)
	}
	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "index.json"), append(b, '\n')); err != nil {
		return err
	}
	adv, err := readRegistryFile(root, "advisories.json")
	if os.IsNotExist(err) {
		adv, err = []byte("{\"version\": 1, \"advisories\": []}\n"), nil
	}
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "advisories.json"), adv); err != nil {
		return err
	}
	for _, e := range idx.Plugins {
		dir := filepath.Dir(filepath.FromSlash(e.Manifest))
		input := inputs[e.Ref]
		for _, name := range e.Files {
			if err := writeFile(filepath.Join(out, dir, filepath.FromSlash(name)), input.files[name]); err != nil {
				return err
			}
		}
		detail, xerr := sokelgen.ExportManifestJSON(input.manifest, input.doc)
		if xerr != nil {
			return fmt.Errorf("%s: %w", e.Ref, xerr)
		}
		if err := writeFile(filepath.Join(out, "details", filepath.FromSlash(e.Ref)+".json"), detail); err != nil {
			return err
		}
	}
	// GitHub Pages runs Jekyll by default, which drops files and directories it does not like.
	if err := writeFile(filepath.Join(out, pagesMarker), []byte(siteOwner)); err != nil {
		return err
	}
	return nil
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func copyDir(src, dst string) error {
	dir := filepath.Base(src)
	source, err := os.OpenRoot(filepath.Dir(src))
	if err != nil {
		return err
	}
	defer source.Close()
	if _, err := sourceInfo(source, dir, true); err != nil {
		return err
	}
	return fs.WalkDir(source.FS(), dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := filepath.FromSlash(path)
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := readSourceFile(source, name)
		if err != nil {
			return err
		}
		return writeFile(target, data)
	})
}
