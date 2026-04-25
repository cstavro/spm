package resolver_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/resolver"
)

// makeLocalSkill sets up a skill source directory with the given files and
// returns the absolute source path.
func makeLocalSkill(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		abs := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestLocalResolverUsesProjectDir verifies that a relative source path in a
// SkillEntry is resolved relative to projectDir, not relative to cwd.
func TestLocalResolverUsesProjectDir(t *testing.T) {
	// Set up a projectDir with a skill subdirectory.
	projectDir := t.TempDir()
	skillSrc := filepath.Join(projectDir, "my-local-skill")
	if err := os.MkdirAll(skillSrc, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillSrc, "SKILL.md"), []byte("# skill"), 0644); err != nil {
		t.Fatal(err)
	}

	// Use a relative source path (as it would appear in spm.json).
	entry := config.SkillEntry{Source: "./my-local-skill"}
	r := resolver.NewLocalResolver()
	resolved, err := r.Resolve(projectDir, "my-local-skill", entry, nil, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}

	// The resolved files should map to paths under projectDir/my-local-skill.
	for rel, abs := range resolved.Files {
		want := filepath.Join(skillSrc, rel)
		if abs != want {
			t.Errorf("file %q: got abs path %q, want %q", rel, abs, want)
		}
	}
}

// TestLocalResolverDoesNotUseCwd verifies that if cwd != projectDir, sources
// are still resolved from projectDir.
func TestLocalResolverDoesNotUseCwd(t *testing.T) {
	// Create projectDir with skill source.
	projectDir := t.TempDir()
	skillSrc := filepath.Join(projectDir, "skill-a")
	if err := os.MkdirAll(skillSrc, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillSrc, "file.txt"), []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}

	// Change cwd to a completely different temp dir (simulates running from a subdir).
	otherCwd := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(otherCwd); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)

	entry := config.SkillEntry{Source: "./skill-a"}
	r := resolver.NewLocalResolver()
	// Should succeed because it resolves relative to projectDir, not otherCwd.
	resolved, err := r.Resolve(projectDir, "skill-a", entry, nil, false)
	if err != nil {
		t.Fatalf("Resolve failed (should use projectDir, not cwd): %v", err)
	}
	if len(resolved.Files) == 0 {
		t.Error("expected at least one resolved file")
	}
}

// TestLocalResolverAbsolutePath verifies that absolute source paths work
// regardless of projectDir.
func TestLocalResolverAbsolutePath(t *testing.T) {
	skillSrc := makeLocalSkill(t, map[string]string{"SKILL.md": "# hello"})
	projectDir := t.TempDir() // different from skillSrc

	entry := config.SkillEntry{Source: skillSrc} // absolute path
	r := resolver.NewLocalResolver()
	resolved, err := r.Resolve(projectDir, "abs-skill", entry, nil, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(resolved.Files) == 0 {
		t.Error("expected files for absolute path source")
	}
}

// TestLocalResolverSourceNotDirectory verifies an error is returned when the
// source path exists but is a file, not a directory.
func TestLocalResolverSourceNotDirectory(t *testing.T) {
	projectDir := t.TempDir()
	filePath := filepath.Join(projectDir, "not-a-dir.txt")
	if err := os.WriteFile(filePath, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	entry := config.SkillEntry{Source: filePath}
	r := resolver.NewLocalResolver()
	_, err := r.Resolve(projectDir, "bad", entry, nil, false)
	if err == nil {
		t.Fatal("expected error for non-directory source, got nil")
	}
}

// TestLocalResolverSourceMissing verifies an error is returned when the source
// directory does not exist.
func TestLocalResolverSourceMissing(t *testing.T) {
	projectDir := t.TempDir()
	entry := config.SkillEntry{Source: "./no-such-dir"}
	r := resolver.NewLocalResolver()
	_, err := r.Resolve(projectDir, "missing", entry, nil, false)
	if err == nil {
		t.Fatal("expected error for missing source dir, got nil")
	}
}

// TestLocalResolverHashSkipPath verifies that when forceLatest=false and the
// content hash matches the existing lock entry, the lock entry is reused
// without re-computing a fresh LockEntry.
func TestLocalResolverHashSkipPath(t *testing.T) {
	projectDir := t.TempDir()
	skillSrc := makeLocalSkill(t, map[string]string{"SKILL.md": "static content"})

	entry := config.SkillEntry{Source: skillSrc}
	r := resolver.NewLocalResolver()

	// First resolve to capture the real hash.
	first, err := r.Resolve(projectDir, "cached-skill", entry, nil, false)
	if err != nil {
		t.Fatalf("first Resolve failed: %v", err)
	}
	hash := first.LockEntry.ContentHash
	if hash == "" {
		t.Fatal("expected non-empty ContentHash from first resolve")
	}

	// Second resolve with matching lock entry — should use the skip path.
	existing := first.LockEntry
	second, err := r.Resolve(projectDir, "cached-skill", entry, &existing, false)
	if err != nil {
		t.Fatalf("second Resolve failed: %v", err)
	}
	if second.LockEntry.ContentHash != hash {
		t.Errorf("expected same hash on skip path, got %q", second.LockEntry.ContentHash)
	}
	// The returned LockEntry should be the existing one (pointer-equal fields).
	if second.LockEntry.Source != existing.Source {
		t.Errorf("expected existing lock entry to be reused")
	}
}

// TestLocalResolverForceLatestBypassesHash verifies that forceLatest=true
// always produces a fresh LockEntry even when the hash matches.
func TestLocalResolverForceLatestBypassesHash(t *testing.T) {
	projectDir := t.TempDir()
	skillSrc := makeLocalSkill(t, map[string]string{"SKILL.md": "content"})
	entry := config.SkillEntry{Source: skillSrc}
	r := resolver.NewLocalResolver()

	first, err := r.Resolve(projectDir, "s", entry, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	existing := first.LockEntry
	// Pretend something changed in the lock (e.g. extra metadata).
	existing.ResolvedVersion = "custom"

	second, err := r.Resolve(projectDir, "s", entry, &existing, true)
	if err != nil {
		t.Fatal(err)
	}
	// forceLatest=true: should produce new LockEntry, NOT reuse existing.
	if second.LockEntry.ResolvedVersion == "custom" {
		t.Error("expected forceLatest=true to produce new LockEntry, not reuse existing")
	}
}

// TestLocalResolverCollectsAllFiles verifies the resolver walks subdirectories.
func TestLocalResolverCollectsAllFiles(t *testing.T) {
	projectDir := t.TempDir()
	skillSrc := makeLocalSkill(t, map[string]string{
		"SKILL.md":       "root",
		"scripts/run.sh": "#!/bin/sh",
		"scripts/lib.sh": "# lib",
	})

	entry := config.SkillEntry{Source: skillSrc}
	r := resolver.NewLocalResolver()
	resolved, err := r.Resolve(projectDir, "multi", entry, nil, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(resolved.Files) != 3 {
		t.Errorf("expected 3 files, got %d: %v", len(resolved.Files), resolved.Files)
	}
}
