package resolver_test

import (
	"testing"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/resolver"
)

// ---------------------------------------------------------------------------
// For (dispatch)
// ---------------------------------------------------------------------------

func TestFor_GitHub(t *testing.T) {
	r, err := resolver.For("github:owner/repo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r == nil {
		t.Fatal("expected non-nil resolver for github: source")
	}
}

func TestFor_LocalRelative(t *testing.T) {
	for _, src := range []string{"./foo", "../bar"} {
		r, err := resolver.For(src)
		if err != nil {
			t.Fatalf("For(%q) unexpected error: %v", src, err)
		}
		if r == nil {
			t.Fatalf("For(%q) returned nil resolver", src)
		}
	}
}

func TestFor_LocalAbsolute(t *testing.T) {
	r, err := resolver.For("/abs/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r == nil {
		t.Fatal("expected non-nil resolver for absolute path")
	}
}

func TestFor_LocalHome(t *testing.T) {
	r, err := resolver.For("~/skills/foo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r == nil {
		t.Fatal("expected non-nil resolver for ~/ path")
	}
}

func TestFor_UnknownScheme(t *testing.T) {
	_, err := resolver.For("s3:bucket/key")
	if err == nil {
		t.Fatal("expected error for unknown scheme, got nil")
	}
}

func TestFor_EmptySource(t *testing.T) {
	_, err := resolver.For("")
	if err == nil {
		t.Fatal("expected error for empty source, got nil")
	}
}

// ---------------------------------------------------------------------------
// ResolveOne (dispatch convenience wrapper) — local source only to avoid net
// ---------------------------------------------------------------------------

func TestResolveOne_LocalSuccess(t *testing.T) {
	// Create a real local skill directory.
	projectDir := t.TempDir()
	skillSrc := makeLocalSkill(t, map[string]string{"SKILL.md": "# hello"})

	entry := config.SkillEntry{Source: skillSrc} // absolute path
	resolved, err := resolver.ResolveOne(projectDir, "test-skill", entry, nil, false)
	if err != nil {
		t.Fatalf("ResolveOne failed: %v", err)
	}
	if resolved.Name != "test-skill" {
		t.Errorf("unexpected name: %q", resolved.Name)
	}
	if len(resolved.Files) == 0 {
		t.Error("expected at least one file")
	}
}

func TestResolveOne_UnknownSchemeError(t *testing.T) {
	projectDir := t.TempDir()
	entry := config.SkillEntry{Source: "ftp:something"}
	_, err := resolver.ResolveOne(projectDir, "bad", entry, nil, false)
	if err == nil {
		t.Fatal("expected error for unknown source scheme")
	}
}

func TestResolveOne_MissingLocalDirError(t *testing.T) {
	projectDir := t.TempDir()
	entry := config.SkillEntry{Source: "./does-not-exist"}
	_, err := resolver.ResolveOne(projectDir, "bad", entry, nil, false)
	if err == nil {
		t.Fatal("expected error for missing local dir")
	}
}
