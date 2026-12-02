package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSiteRejectsSourceAndUnownedOutput(t *testing.T) {
	for _, destination := range []string{"source", "ancestor", "site-assets", "unowned"} {
		t.Run(destination, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "source")
			input := fixture(t, map[string]string{"fixture/demo": "1.0.0"}, "")
			if err := copyDir(input, root); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(parent, destination)
			switch destination {
			case "ancestor":
				out = parent
			case "site-assets":
				out = filepath.Join(root, "site")
			}
			keep := filepath.Join(out, "keep.txt")
			mustWrite(t, keep, "unrelated content")
			if err := runSite(root, out); err == nil {
				t.Error("expected the unsafe output to be rejected")
			}
			raw, err := os.ReadFile(keep)
			if err != nil || string(raw) != "unrelated content" {
				t.Errorf("destination content must survive: %v", err)
			}
		})
	}
}

func TestSiteRebuildOnlyReplacesCompletedOutput(t *testing.T) {
	root := fixture(t, map[string]string{"fixture/demo": "1.0.0"}, "")
	out := filepath.Join(t.TempDir(), "missing-parent", "published")
	if err := runSite(root, out); err != nil {
		t.Fatal(err)
	}

	// A site produced by an older build has an empty Pages marker.
	mustWrite(t, filepath.Join(out, ".nojekyll"), "")
	mustWrite(t, filepath.Join(root, "site", "index.html"), "second build")
	if err := runSite(root, out); err != nil {
		t.Fatalf("rebuild of previously generated output: %v", err)
	}

	app := filepath.Join(root, "site")
	if err := os.Rename(app, filepath.Join(root, "saved-site")); err != nil {
		t.Fatal(err)
	}
	if err := runSite(root, out); err == nil {
		t.Error("expected the missing source site to fail to build")
	}
	raw, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil || string(raw) != "second build" {
		t.Errorf("last published copy must survive: %v", err)
	}
}

func TestSiteRejectsSymlinkOutput(t *testing.T) {
	root := fixture(t, map[string]string{"fixture/demo": "1.0.0"}, "")
	out := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, out); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := runSite(root, out); err == nil {
		t.Error("expected a symbolic output path to be rejected")
	}
	if info, err := os.Lstat(out); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("output symlink must remain in place: %v", err)
	}

	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(filepath.Join(root, "site"), alias); err != nil {
		t.Fatal(err)
	}
	if err := runSite(root, filepath.Join(alias, "new-output")); err == nil {
		t.Error("expected output under a symbolic alias of the inputs to be rejected")
	}
}

func TestInstallSiteRestoresPreviousOutputWhenSwapFails(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "site")
	mustWrite(t, filepath.Join(out, pagesMarker), siteOwner)
	mustWrite(t, filepath.Join(out, "index.html"), "last build")

	backup := filepath.Join(parent, "previous")
	keepBackup, err := installSite(filepath.Join(parent, "missing-build"), out, backup)
	if err == nil || keepBackup {
		t.Errorf("expected a failed replacement with the previous output restored: %v, keep backup %v", err, keepBackup)
	}
	if raw, err := os.ReadFile(filepath.Join(out, "index.html")); err != nil || string(raw) != "last build" {
		t.Errorf("last published copy must survive: %v", err)
	}
}
