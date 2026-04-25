package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cstavro/spm/internal/config"
)

func TestFindProjectDir_CurrentDir(t *testing.T) {
	// spm.json in the start dir — should return start dir.
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := config.FindProjectDir(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != tmp {
		t.Errorf("got %q, want %q", got, tmp)
	}
}

func TestFindProjectDir_ParentDir(t *testing.T) {
	// spm.json in a parent dir, cwd is a subdirectory.
	tmp := t.TempDir()
	sub := filepath.Join(tmp, "a", "b", "c")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := config.FindProjectDir(sub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != tmp {
		t.Errorf("got %q, want %q", got, tmp)
	}
}

func TestFindProjectDir_NoSpmJson(t *testing.T) {
	// No spm.json anywhere — should return the start dir without error.
	tmp := t.TempDir()
	sub := filepath.Join(tmp, "x", "y")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	got, err := config.FindProjectDir(sub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != sub {
		t.Errorf("got %q, want %q (start dir)", got, sub)
	}
}

func TestFindProjectDir_NearestAncestor(t *testing.T) {
	// spm.json in both parent and grandparent — nearest (parent) wins.
	tmp := t.TempDir()
	parent := filepath.Join(tmp, "parent")
	child := filepath.Join(parent, "child")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "spm.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}
	got, err := config.FindProjectDir(child)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != parent {
		t.Errorf("got %q, want %q (nearest ancestor)", got, parent)
	}
}
