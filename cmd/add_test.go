package cmd

import "testing"

// TestDeriveSkillName covers all documented cases for the deriveSkillName
// helper (pure function, no I/O).
func TestDeriveSkillName(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		// GitHub sources — last segment is the skill name.
		{"github:owner/repo", "repo"},
		{"github:owner/repo/subdir", "subdir"},
		{"github:owner/repo/a/b/c", "c"},
		// Local relative paths.
		{"./my-skill", "my-skill"},
		{"../parent-skill", "parent-skill"},
		{"./path/to/my-skill", "my-skill"},
		// Absolute path.
		{"/abs/path/skill", "skill"},
		// Trailing slash — last non-empty segment still returned.
		{"github:owner/repo/subdir/", "subdir"},
		{"./my-skill/", "my-skill"},
		// Edge: empty string.
		{"", ""},
	}

	for _, tc := range cases {
		got := deriveSkillName(tc.source)
		if got != tc.want {
			t.Errorf("deriveSkillName(%q) = %q, want %q", tc.source, got, tc.want)
		}
	}
}
