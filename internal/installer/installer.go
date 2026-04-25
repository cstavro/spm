package installer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/cstavro/spm/internal/resolver"
)

const SkillsDir = ".agents/skills"

// Install copies a resolved skill into .agents/skills/<name>/.
// It removes any previously installed files for that skill before writing.
func Install(projectDir string, skill *resolver.ResolvedSkill) error {
	destRoot := filepath.Join(projectDir, SkillsDir, skill.Name)

	// Remove previous installation.
	if err := os.RemoveAll(destRoot); err != nil {
		return fmt.Errorf("removing old skill %q: %w", skill.Name, err)
	}

	for rel, src := range skill.Files {
		dest := filepath.Join(destRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return fmt.Errorf("creating dirs for %s: %w", rel, err)
		}
		if err := copyFile(src, dest); err != nil {
			return fmt.Errorf("installing file %s: %w", rel, err)
		}
	}

	// Clean up any temporary directory created during resolution (e.g. GitHub tarball extraction).
	// Failure here is non-fatal: the skill is already installed successfully and the OS will
	// eventually reclaim the temp directory.
	if skill.TmpDir != "" {
		_ = os.RemoveAll(skill.TmpDir)
	}

	return nil
}

// Uninstall removes a skill's directory from .agents/skills/<name>/.
func Uninstall(projectDir, name string) error {
	destRoot := filepath.Join(projectDir, SkillsDir, name)
	if err := os.RemoveAll(destRoot); err != nil {
		return fmt.Errorf("removing skill %q: %w", name, err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
