package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// runBase is the pull request gate: the head tree passes admission, and every entry whose files changed against the
// base branch raises its version. Without the bump the platform's "update available" badge and version-matched
// advisories never see the change: installs keep the old contract while the catalog quietly serves a new one.
// A changed or new entry also has its container image pinned (imageProblems). A removed entry is a delisting
// (installed copies keep working, no more updates or advisories); it is reported, not refused — review decides.
func runBase(root, baseRoot string) error {
	head, mans, err := admit(root)
	if err != nil {
		return err
	}
	base, _, err := build(baseRoot)
	if err != nil {
		return fmt.Errorf("the base branch does not build (fix main first): %w", err)
	}
	baseVer := map[string]string{}
	for _, e := range base.Plugins {
		baseVer[e.Ref] = e.Version
	}
	var problems, notes []string
	for _, e := range head.Plugins {
		old, existed := baseVer[e.Ref]
		delete(baseVer, e.Ref)
		if !existed {
			notes = append(notes, fmt.Sprintf("new entry %s %s", e.Ref, e.Version))
			p, n := imageProblems(e.Ref, mans[e.Ref].manifest)
			problems, notes = append(problems, p...), append(notes, n...)
			continue
		}
		same, err := sameTree(entryDir(root, e.Ref), entryDir(baseRoot, e.Ref))
		if err != nil {
			return err
		}
		if same {
			continue
		}
		if c := compareVersions(e.Version, old); c <= 0 {
			problems = append(problems, fmt.Sprintf("%s changed but its version did not go up (base %s, this change %s): raise plugin.version in the manifest", e.Ref, old, e.Version))
			continue
		}
		notes = append(notes, fmt.Sprintf("updated %s %s -> %s", e.Ref, old, e.Version))
		p, n := imageProblems(e.Ref, mans[e.Ref].manifest)
		problems, notes = append(problems, p...), append(notes, n...)
	}
	for ref := range baseVer {
		notes = append(notes, "delisted "+ref)
	}
	sort.Strings(notes)
	for _, n := range notes {
		fmt.Println("build-index:", n)
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("%d problems with the changed entries:\n  - %s", len(problems), strings.Join(problems, "\n  - "))
	}
	fmt.Printf("build-index: %d entries pass against the base branch\n", len(head.Plugins))
	return nil
}

func entryDir(root, ref string) string {
	return filepath.Join(root, pluginsSub, filepath.FromSlash(ref))
}

// sameTree reports whether two entry directories hold the same files with the same contents.
func sameTree(a, b string) (bool, error) {
	ha, err := treeHash(a)
	if err != nil {
		return false, err
	}
	hb, err := treeHash(b)
	if err != nil {
		return false, err
	}
	return ha == hb, nil
}

func treeHash(dir string) (string, error) {
	source, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer source.Close()
	h := sha256.New()
	err = fs.WalkDir(source.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := readSourceFile(source, filepath.FromSlash(p))
		if err != nil {
			return err
		}
		if isManifestFile(p) {
			b = comparableManifest(b)
		}
		fmt.Fprintf(h, "%s\x00%d\x00", p, len(b))
		h.Write(b)
		return nil
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

// compareVersions orders two versions of the form v?MAJOR.MINOR.PATCH(-prerelease)? (admission has validated both):
// numbers compare numerically, a release is above its prereleases, prerelease identifiers compare per semver.
func compareVersions(a, b string) int {
	ca, pa := splitVersion(a)
	cb, pb := splitVersion(b)
	for i := 0; i < 3; i++ {
		if ca[i] != cb[i] {
			if ca[i] < cb[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case pa == pb:
		return 0
	case pa == "":
		return 1
	case pb == "":
		return -1
	default:
		return slices.CompareFunc(strings.Split(pa, "."), strings.Split(pb, "."), comparePrereleaseID)
	}
}

func comparePrereleaseID(a, b string) int {
	aNumeric := a != "" && strings.Trim(a, "0123456789") == ""
	bNumeric := b != "" && strings.Trim(b, "0123456789") == ""
	switch {
	case aNumeric && bNumeric:
		// Compare decimal magnitudes without converting to fixed-width numbers.
		a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
		if order := cmp.Compare(len(a), len(b)); order != 0 {
			return order
		}
	case aNumeric:
		return -1
	case bNumeric:
		return 1
	}
	return strings.Compare(a, b)
}

func splitVersion(v string) ([3]int, string) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	core, pre, _ := strings.Cut(v, "-")
	var n [3]int
	for i, part := range strings.SplitN(core, ".", 3) {
		n[i], _ = strconv.Atoi(part)
	}
	return n, pre
}

func isManifestFile(rel string) bool {
	return slices.Contains(manifestNames, rel)
}

// comparableManifest ignores formatting and compares an immutable container by
// its digest. Changing its registry or tag does not change the pinned artifact.
func comparableManifest(b []byte) []byte {
	var doc any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return withoutCommentLines(b)
	}
	if m, ok := doc.(map[string]any); ok {
		if d, ok := m["deployment"].(map[string]any); ok {
			if ts, ok := d["targets"].([]any); ok {
				for _, tg := range ts {
					tm, ok := tg.(map[string]any)
					if !ok || tm["kind"] != "container" {
						continue
					}
					ref, _ := tm["ref"].(string)
					if digest := immutableImageDigest(ref); digest != "" {
						tm["ref"] = map[string]string{"digest": digest}
					}
				}
			}
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return withoutCommentLines(b)
	}
	return out
}

// withoutCommentLines drops whole-line YAML comments: they do not change what the manifest declares, so editing
// them is not a new version. End-of-line comments stay (a # inside a value is not always a comment).
func withoutCommentLines(b []byte) []byte {
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n"))
}
