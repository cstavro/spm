package installer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/installer"
	"github.com/cstavro/spm/internal/resolver"
)

// makeSkillFiles creates a temp dir with a small set of files and returns
// a Files map suitable for a ResolvedSkill.
func makeSkillFiles(t *testing.T, names ...string) (tmpDir string, files map[string]string) {
	t.Helper()
	tmpDir = t.TempDir()
	files = make(map[string]string)
	for _, n := range names {
		abs := filepath.Join(tmpDir, n)
		if err := os.MkdirAll(filepath.Dir(abs), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte("content of "+n), 0644); err != nil {
			t.Fatal(err)
		}
		files[n] = abs
	}
	return
}

// TestInstallRelativeToProjectDir verifies that Install writes files to
// <projectDir>/.agents/skills/<name>/, not relative to cwd.
func TestInstallRelativeToProjectDir(t *testing.T) {
	// projectDir is different from cwd (test runs in OS tmp, cwd is the test binary dir).
	projectDir := t.TempDir()

	tmpDir, files := makeSkillFiles(t, "SKILL.md", "scripts/run.sh")

	skill := &resolver.ResolvedSkill{
		Name:   "my-skill",
		TmpDir: tmpDir,
		Files:  files,
		LockEntry: config.LockEntry{
			Source: "local",
			Files:  []string{"SKILL.md", "scripts/run.sh"},
		},
	}

	if err := installer.Install(projectDir, skill); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Check each file landed under projectDir/.agents/skills/my-skill/
	for rel := range files {
		dest := filepath.Join(projectDir, installer.SkillsDir, "my-skill", rel)
		if _, err := os.Stat(dest); err != nil {
			t.Errorf("expected file at %s: %v", dest, err)
		}
	}

	// Ensure nothing was written under cwd's .agents/skills (unrelated dir check
	// via the SkillsDir constant path being absent in cwd).
	cwdSkill := filepath.Join(".", installer.SkillsDir, "my-skill")
	if _, err := os.Stat(cwdSkill); err == nil {
		t.Errorf("file written to cwd .agents/skills instead of projectDir: %s", cwdSkill)
	}
}

// TestInstallPathStructure verifies the exact directory layout.
func TestInstallPathStructure(t *testing.T) {
	projectDir := t.TempDir()
	_, files := makeSkillFiles(t, "SKILL.md")

	skill := &resolver.ResolvedSkill{
		Name:  "caveman",
		Files: files,
		LockEntry: config.LockEntry{
			Source: "local",
			Files:  []string{"SKILL.md"},
		},
	}

	if err := installer.Install(projectDir, skill); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	want := filepath.Join(projectDir, ".agents", "skills", "caveman", "SKILL.md")
	if _, err := os.Stat(want); err != nil {
		t.Errorf("expected file at exact path %s: %v", want, err)
	}
}

// TestUninstallRelativeToProjectDir verifies Uninstall removes from projectDir.
func TestUninstallRelativeToProjectDir(t *testing.T) {
	projectDir := t.TempDir()
	skillDir := filepath.Join(projectDir, installer.SkillsDir, "old-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "file.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := installer.Uninstall(projectDir, "old-skill"); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}

	if _, err := os.Stat(skillDir); err == nil {
		t.Errorf("skill dir still exists after Uninstall: %s", skillDir)
	}
}

// TestInstallCleansTmpDir verifies that Install removes the TmpDir after
// copying files — this is the cleanup path for GitHub tarball extraction.
func TestInstallCleansTmpDir(t *testing.T) {
	projectDir := t.TempDir()
	srcTmp, files := makeSkillFiles(t, "SKILL.md")

	skill := &resolver.ResolvedSkill{
		Name:   "tmp-skill",
		TmpDir: srcTmp,
		Files:  files,
		LockEntry: config.LockEntry{
			Source: "github:o/r",
			Files:  []string{"SKILL.md"},
		},
	}

	if err := installer.Install(projectDir, skill); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// TmpDir must be removed after successful install.
	if _, err := os.Stat(srcTmp); err == nil {
		t.Errorf("TmpDir %s still exists after Install; expected removal", srcTmp)
	}
}

// TestInstallReplacesExistingSkill verifies that a second Install for the same
// skill name removes the old files before writing new ones.
func TestInstallReplacesExistingSkill(t *testing.T) {
	projectDir := t.TempDir()

	// First install: one file.
	_, files1 := makeSkillFiles(t, "old-file.md")
	skill1 := &resolver.ResolvedSkill{
		Name:      "my-skill",
		Files:     files1,
		LockEntry: config.LockEntry{Source: "local", Files: []string{"old-file.md"}},
	}
	if err := installer.Install(projectDir, skill1); err != nil {
		t.Fatal(err)
	}

	// Second install: different file.
	_, files2 := makeSkillFiles(t, "new-file.md")
	skill2 := &resolver.ResolvedSkill{
		Name:      "my-skill",
		Files:     files2,
		LockEntry: config.LockEntry{Source: "local", Files: []string{"new-file.md"}},
	}
	if err := installer.Install(projectDir, skill2); err != nil {
		t.Fatal(err)
	}

	skillDir := filepath.Join(projectDir, installer.SkillsDir, "my-skill")

	// New file must be present.
	if _, err := os.Stat(filepath.Join(skillDir, "new-file.md")); err != nil {
		t.Errorf("new-file.md missing after re-install: %v", err)
	}
	// Old file must be gone (clean reinstall).
	if _, err := os.Stat(filepath.Join(skillDir, "old-file.md")); err == nil {
		t.Error("old-file.md still present after re-install; expected removal")
	}
}

// TestInstallBadSourceFile verifies Install returns an error when a source
// file in the Files map does not exist.
func TestInstallBadSourceFile(t *testing.T) {
	projectDir := t.TempDir()

	skill := &resolver.ResolvedSkill{
		Name: "bad-skill",
		Files: map[string]string{
			"SKILL.md": "/nonexistent/path/SKILL.md",
		},
		LockEntry: config.LockEntry{Source: "local", Files: []string{"SKILL.md"}},
	}

	err := installer.Install(projectDir, skill)
	if err == nil {
		t.Fatal("expected error for missing source file, got nil")
	}
}

// TestUninstallNonExistentSkill verifies Uninstall is a no-op (no error) when
// the skill directory does not exist.
func TestUninstallNonExistentSkill(t *testing.T) {
	projectDir := t.TempDir()
	if err := installer.Uninstall(projectDir, "ghost-skill"); err != nil {
		t.Errorf("expected no error uninstalling non-existent skill, got %v", err)
	}
}
