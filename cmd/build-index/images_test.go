package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestDeploymentReferenceGate(t *testing.T) {
	first := "@sha256:" + strings.Repeat("ab", 32)
	second := "@sha256:" + strings.Repeat("cd", 32)
	for _, c := range []struct {
		name, kind, oldRef, newRef, version, wantError string
	}{
		{"same pinned artifact on a mirror", "container", "old.example/demo:v1" + first, "mirror.example/demo:v1" + first, "1.0.0", ""},
		{"digest without repository", "container", "old.example/demo:v1" + first, first, "1.0.0", "version did not go up"},
		{"changed digest", "container", "old.example/demo:v1" + first, "old.example/demo:v1" + second, "1.0.0", "version did not go up"},
		{"changed digest with version increase", "container", "old.example/demo:v1" + first, "old.example/demo:v1" + second, "1.0.1", ""},
		{"latest pinned mirror", "container", "old.example/demo:v1" + first, "mirror.example/demo:latest" + first, "1.0.0", "version did not go up"},
		{"tag-only migration", "container", "old.example/demo:v1", "mirror.example/demo:v1", "1.0.0", "version did not go up"},
		{"official tag-only update", "container", "old.example/demo:v1" + first, "mirror.example/demo:v2", "1.0.1", "pin the image by digest"},
		{"unchanged grandfathered tag", "container", "old.example/demo:v1", "old.example/demo:v1", "1.0.0", ""},
		{"changed binary", "binary", "https://old.example/demo", "https://mirror.example/demo", "1.0.0", "version did not go up"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ref := "sokel/demo"
			withTarget := func(root, artifact string) {
				p := filepath.Join(entryDir(root, ref), "manifest.yml")
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				mustWrite(t, p, string(data)+"deployment:\n  targets:\n    - {kind: "+c.kind+", ref: "+strconv.Quote(artifact)+"}\n")
			}
			base := fixture(t, map[string]string{ref: "1.0.0"}, "")
			head := fixture(t, map[string]string{ref: c.version}, "")
			withTarget(base, c.oldRef)
			withTarget(head, c.newRef)
			err := runBase(head, base)
			if c.wantError == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if c.wantError != "" && (err == nil || !strings.Contains(err.Error(), c.wantError)) {
				t.Errorf("expected %q, got %v", c.wantError, err)
			}
		})
	}
}
