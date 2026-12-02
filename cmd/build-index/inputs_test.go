package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEntryInputNestedGuide(t *testing.T) {
	const guide = "# Example guide\n"
	const translation = "# Translated example\n"
	for _, file := range []string{"manifest.yaml", "manifest.json", "sokel.yml"} {
		t.Run(file, func(t *testing.T) {
			root := fixture(t, map[string]string{"acme/foo": "1.0.0"}, "")
			dir := entryDir(root, "acme/foo")
			manifest, err := os.ReadFile(filepath.Join(dir, "manifest.yml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(dir, "manifest.yml")); err != nil {
				t.Fatal(err)
			}
			src := strings.Replace(string(manifest), "desc: test", "desc: test, doc: docs/guide.md", 1)
			if strings.HasSuffix(file, ".json") {
				src = `{"plugin":{"name":"foo","org":"acme","label":"foo","desc":"test","version":"1.0.0","doc":"docs/guide.md"},"operations":[{"id":"ping","label":"Ping","inputs":[],"outputs":[]}]}`
			}
			mustWrite(t, filepath.Join(dir, file), src)
			mustWrite(t, filepath.Join(dir, "docs/guide.md"), guide)
			locale, err := json.Marshal(map[string]string{guide: translation})
			if err != nil {
				t.Fatal(err)
			}
			mustWrite(t, filepath.Join(dir, "locales/en.json"), string(locale))
			out := filepath.Join(t.TempDir(), "out")
			if err := runSite(root, out); err != nil {
				t.Fatal(err)
			}
			for name, want := range map[string]string{
				"manifest.yml": src, "docs/guide.md": guide, "locales/en.json": string(locale),
			} {
				got, err := os.ReadFile(filepath.Join(entryDir(out, "acme/foo"), name))
				if err != nil || string(got) != want {
					t.Errorf("published %s differs from input: %v", name, err)
				}
			}
			raw, err := os.ReadFile(filepath.Join(out, "details/acme/foo.json"))
			if err != nil {
				t.Fatal(err)
			}
			var detail struct {
				Doc     string
				Locales map[string]map[string]string
			}
			if err := json.Unmarshal(raw, &detail); err != nil {
				t.Fatal(err)
			}
			if detail.Doc != guide || detail.Locales["en"][guide] != translation {
				t.Error("detail must use the same guide and translation as the entry")
			}
		})
	}
}

func TestEntryInputRejectsSymlinks(t *testing.T) {
	for _, name := range []string{"manifest.yml", "locales", "locales/en.json", "README.md", "docs/guide.md"} {
		t.Run(name, func(t *testing.T) {
			root := fixture(t, map[string]string{"acme/foo": "1.0.0"}, "")
			dir := entryDir(root, "acme/foo")
			manifestPath := filepath.Join(dir, "manifest.yml")
			if name == "docs/guide.md" {
				src, err := os.ReadFile(manifestPath)
				if err != nil {
					t.Fatal(err)
				}
				mustWrite(t, manifestPath, strings.Replace(string(src), "desc: test", "desc: test, doc: docs/guide.md", 1))
			}
			if name == "docs/guide.md" || name == "README.md" {
				mustWrite(t, filepath.Join(dir, name), "# Example guide\n")
			}
			path := filepath.Join(dir, name)
			real := path + ".fixture"
			if err := os.Rename(path, real); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Base(real), path); err != nil {
				t.Fatal(err)
			}
			_, _, err := admit(root)
			if err == nil || !strings.Contains(err.Error(), "symbolic link") {
				t.Errorf("admission must reject symbolic links in entry inputs: %v", err)
			}
		})
	}
}

func TestEntryInputRequiresMarkdownGuide(t *testing.T) {
	for _, name := range []string{"docs/guide.html", "docs/guide.svg", "docs/guide.md.txt"} {
		t.Run(name, func(t *testing.T) {
			root := fixture(t, map[string]string{"acme/foo": "1.0.0"}, "")
			dir := entryDir(root, "acme/foo")
			manifestPath := filepath.Join(dir, "manifest.yml")
			src, err := os.ReadFile(manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			mustWrite(t, manifestPath, strings.Replace(string(src), "desc: test", "desc: test, doc: "+name, 1))
			mustWrite(t, filepath.Join(dir, name), "Example guide.\n")
			if err := runSite(root, filepath.Join(t.TempDir(), "out")); err == nil || !strings.Contains(err.Error(), "must be a Markdown (.md) file") {
				t.Errorf("publication must reject a non-Markdown guide: %v", err)
			}
		})
	}
}

func TestSiteInputRejectsSymlink(t *testing.T) {
	root := fixture(t, map[string]string{"acme/foo": "1.0.0"}, "")
	mustWrite(t, filepath.Join(root, "site/example.txt"), "Example site asset.\n")
	if err := os.Symlink("example.txt", filepath.Join(root, "site/example-link.txt")); err != nil {
		t.Fatal(err)
	}
	if err := runSite(root, filepath.Join(t.TempDir(), "out")); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Errorf("site publication must reject symbolic links: %v", err)
	}
}
