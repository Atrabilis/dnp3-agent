package main

import "testing"

func TestFormatVersion(t *testing.T) {
	rev := "def1234567890abcdef1234567890abcdef12345"
	cases := []struct {
		label string
		vcs   buildVCS
		want  string
	}{
		{"v1.1.0-0-gdef1234", buildVCS{revision: rev}, "v1.1.0-0-gdef1234"},
		{"dnp3-agent/v1.1.0-0-gdef1234", buildVCS{revision: rev}, "v1.1.0-0-gdef1234"},
		{"v1.1.0-0-gdef1234-dirty", buildVCS{revision: rev, modified: true}, "v1.1.0-0-gdef1234-dirty"},
		{"v1.1.0", buildVCS{revision: rev}, "v1.1.0+def123456789"},
		{"v1.1.0", buildVCS{revision: rev, modified: true}, "v1.1.0+def123456789.dirty"},
		{"dev", buildVCS{revision: rev}, "dev+def123456789"},
		{"dev", buildVCS{revision: rev, modified: true}, "dev+def123456789.dirty"},
		{"dev", buildVCS{}, "dev+unknown"},
		{"", buildVCS{}, "dev+unknown"},
	}
	for _, tc := range cases {
		if got := formatVersion(tc.label, tc.vcs); got != tc.want {
			t.Errorf("formatVersion(%q, %+v) = %q, want %q", tc.label, tc.vcs, got, tc.want)
		}
	}
}
