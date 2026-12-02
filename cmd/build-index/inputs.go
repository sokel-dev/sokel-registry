package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/sokel-dev/sokel-plugin-sdk/sokelgen"
)

const publishedManifest = "manifest.yml"

// These are the manifest spellings accepted by the pinned SDK's FindManifest.
var manifestNames = []string{publishedManifest, "manifest.yaml", "manifest.json", "sokel.yaml", "sokel.yml", "sokel.json"}

type entryInput struct {
	manifest *sokelgen.Manifest
	doc      string
	files    map[string][]byte
}

// sourceInfo checks every component without following links. os.Root also
// confines subsequent reads to the source directory if it changes mid-build.
func sourceInfo(root *os.Root, name string, directory bool) (fs.FileInfo, error) {
	if !filepath.IsLocal(name) {
		return nil, fmt.Errorf("%q must be a path inside its source directory", name)
	}
	parts := strings.Split(filepath.Clean(name), string(filepath.Separator))
	var info fs.FileInfo
	var err error
	path := "."
	for i, part := range parts {
		path = filepath.Join(path, part)
		info, err = root.Lstat(path)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%q is a symbolic link", path)
		}
		if i < len(parts)-1 || directory {
			if !info.IsDir() {
				return nil, fmt.Errorf("%q must be a directory", path)
			}
		} else if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%q must be a regular file", path)
		}
	}
	return info, nil
}

func readSourceFile(root *os.Root, name string) ([]byte, error) {
	if _, err := sourceInfo(root, name, false); err != nil {
		return nil, err
	}
	return root.ReadFile(filepath.Clean(name))
}

func readRegistryFile(root, name string) ([]byte, error) {
	source, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer source.Close()
	return readSourceFile(source, name)
}

func sourceFiles(root *os.Root, dir string) ([]fs.DirEntry, error) {
	if _, err := sourceInfo(root, dir, true); err != nil {
		return nil, err
	}
	return fs.ReadDir(root.FS(), dir)
}

// snapshotEntry provides the SDK an isolated copy of just the files used to
// validate a manifest. Publication reuses the same bytes used for validation.
func snapshotEntry(root *os.Root, registryRoot string) (*entryInput, []string, error) {
	var filename string
	for _, candidate := range manifestNames {
		if _, err := sourceInfo(root, candidate, false); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, nil, err
		}
		if filename != "" {
			return nil, nil, fmt.Errorf("more than one manifest (%s and %s) — keep one", filename, candidate)
		}
		filename = candidate
	}
	if filename == "" {
		return nil, nil, fmt.Errorf("no manifest in the plugin entry")
	}
	raw, err := readSourceFile(root, filename)
	if err != nil {
		return nil, nil, err
	}
	m, err := sokelgen.ParseManifest(raw, strings.HasSuffix(filename, ".json"))
	if err != nil {
		return nil, nil, err
	}

	input := &entryInput{files: map[string][]byte{publishedManifest: raw}}
	names := []string{publishedManifest}
	snapshot := map[string][]byte{filename: raw}
	add := func(name string) error {
		if _, exists := snapshot[name]; exists {
			return nil
		}
		data, err := readSourceFile(root, filepath.FromSlash(name))
		if err != nil {
			return err
		}
		snapshot[name] = data
		input.files[name] = data
		names = append(names, name)
		return nil
	}

	locales, err := sourceFiles(root, "locales")
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	for _, locale := range locales {
		if !locale.IsDir() && strings.HasSuffix(locale.Name(), ".json") {
			if err := add("locales/" + locale.Name()); err != nil {
				return nil, nil, err
			}
		}
	}
	if err := add("README.md"); err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	if name := filepath.FromSlash(m.Plugin.Doc); name != "" {
		if !filepath.IsLocal(name) {
			return nil, nil, fmt.Errorf("usage doc %q must stay inside its plugin entry", name)
		}
		name = filepath.ToSlash(filepath.Clean(name))
		if filepath.Ext(name) != ".md" {
			return nil, nil, fmt.Errorf("usage doc %q must be a Markdown (.md) file", name)
		}
		if err := add(name); err != nil {
			return nil, nil, fmt.Errorf("usage doc: %w", err)
		}
		input.doc = string(snapshot[name])
	}

	if icon := strings.TrimSpace(m.Plugin.Icon); icon != "" {
		if sokelgen.IconIsBrand(icon) {
			if err := checkBrand(registryRoot, icon); err != nil {
				return nil, nil, err
			}
		} else {
			if err := add(filepath.ToSlash(filepath.Clean(filepath.FromSlash(icon)))); err != nil {
				return nil, nil, fmt.Errorf("icon must stay inside its plugin entry: %w", err)
			}
			notice := filepath.ToSlash(filepath.Clean(filepath.FromSlash(icon))) + ".license"
			info, err := sourceInfo(root, filepath.FromSlash(notice), false)
			switch {
			case os.IsNotExist(err):
			case err != nil:
				return nil, nil, fmt.Errorf("icon license: %w", err)
			case info.Size() > 64<<10:
				return nil, nil, fmt.Errorf("icon license must be a regular file of at most 64 KB")
			default:
				if err := add(notice); err != nil {
					return nil, nil, fmt.Errorf("icon license: %w", err)
				}
			}
		}
	}

	staged, err := os.MkdirTemp("", "sokel-registry-entry-")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(staged)
	for name, data := range snapshot {
		if err := writeFile(filepath.Join(staged, filepath.FromSlash(name)), data); err != nil {
			return nil, nil, err
		}
	}
	input.manifest, err = sokelgen.LoadManifest(filepath.Join(staged, filename))
	if err != nil {
		return nil, nil, err
	}
	return input, names, nil
}
