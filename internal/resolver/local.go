package resolver

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/cstavro/spm/internal/config"
)

// LocalResolver resolves skills that reference a local directory path.
type LocalResolver struct{}

func NewLocalResolver() *LocalResolver { return &LocalResolver{} }

func (r *LocalResolver) Resolve(projectDir, name string, entry config.SkillEntry, existing *config.LockEntry, forceLatest bool) (*ResolvedSkill, error) {
	srcDir := entry.Source

	// Expand home dir if needed.
	if len(srcDir) >= 2 && srcDir[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		srcDir = filepath.Join(home, srcDir[2:])
	}

	// Make absolute relative to projectDir (directory containing spm.json).
	if !filepath.IsAbs(srcDir) {
		srcDir = filepath.Join(projectDir, srcDir)
	}

	info, err := os.Stat(srcDir)
	if err != nil {
		return nil, fmt.Errorf("local skill %q: %w", name, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("local skill %q: source %q is not a directory", name, srcDir)
	}

	// Walk the source directory, collect files and compute a content hash.
	files := make(map[string]string) // rel -> abs src
	var relPaths []string
	err = filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(srcDir, path)
		files[rel] = path
		relPaths = append(relPaths, rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking local skill %q: %w", name, err)
	}
	sort.Strings(relPaths)

	hash, err := hashFiles(srcDir, relPaths)
	if err != nil {
		return nil, fmt.Errorf("hashing local skill %q: %w", name, err)
	}

	// If lock entry exists and hash matches, and not forcing latest, reuse lock.
	if !forceLatest && existing != nil && existing.ContentHash == hash {
		return &ResolvedSkill{
			Name:      name,
			LockEntry: *existing,
			Files:     files,
		}, nil
	}

	lockEntry := config.LockEntry{
		Source:      entry.Source,
		ContentHash: hash,
		Files:       relPaths,
	}

	return &ResolvedSkill{
		Name:      name,
		LockEntry: lockEntry,
		Files:     files,
	}, nil
}

// hashFiles computes a deterministic SHA-256 over a sorted list of file contents.
func hashFiles(root string, relPaths []string) (string, error) {
	h := sha256.New()
	for _, rel := range relPaths {
		f, err := os.Open(filepath.Join(root, rel))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00", rel)
		if _, err := io.Copy(h, f); err != nil {
			f.Close()
			return "", err
		}
		f.Close()
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
