package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdvisoryExternalLink(t *testing.T) {
	root := fixture(t, map[string]string{"acme/foo": "1.0.0"}, "")
	for _, c := range []struct {
		url  string
		pass bool
	}{
		{"", true},
		{"https://support.example/notice?item=42", true},
		{"http://support.example/notice", true},
		{"ftp://support.example/notice", false},
		{"/notice", false},
		{"https:notice", false},
	} {
		raw, err := json.Marshal(advisoryFile{
			Version: 1,
			Advisories: []advisory{{
				Ref: "acme/foo", Versions: []string{"1.0.0"}, Severity: "warn",
				Reason: "Example advisory", Published: "2026-12-02", URL: c.url,
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(root, "advisories.json"), string(raw))
		_, _, err = admit(root)
		if c.pass && err != nil {
			t.Errorf("valid advisory link %q was refused: %v", c.url, err)
		} else if !c.pass && (err == nil || !strings.Contains(err.Error(), "http or https")) {
			t.Errorf("invalid advisory link %q was admitted: %v", c.url, err)
		}
	}
}
