package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const SkillzFile = "spm.json"

// SkillEntry represents a single skill dependency in spm.json.
type SkillEntry struct {
	// Source is either a local path (./path/to/skill) or a GitHub reference
	// in the form "github:owner/repo[/subdir]".
	Source string `json:"source"`
	// Version is a git tag or commit SHA. Empty means "latest" for GitHub sources.
	Version string `json:"version,omitempty"`
}

// Skillz is the in-memory representation of spm.json.
type Skillz struct {
	Skills map[string]SkillEntry `json:"skills"`
}

// Load reads spm.json from the given directory.
func Load(dir string) (*Skillz, error) {
	path := filepath.Join(dir, SkillzFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Skillz{Skills: make(map[string]SkillEntry)}, nil
		}
		return nil, fmt.Errorf("reading %s: %w", SkillzFile, err)
	}
	var s Skillz
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", SkillzFile, err)
	}
	if s.Skills == nil {
		s.Skills = make(map[string]SkillEntry)
	}
	return &s, nil
}

// FindProjectDir walks up from startDir until it finds a directory containing
// spm.json and returns that directory. If spm.json is not found before the
// filesystem root, it returns startDir (so commands still work in a fresh
// project where spm.json does not yet exist).
func FindProjectDir(startDir string) (string, error) {
	dir := startDir
	for {
		if _, err := os.Stat(filepath.Join(dir, SkillzFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached filesystem root without finding spm.json.
			return startDir, nil
		}
		dir = parent
	}
}

// Save writes spm.json to the given directory.
func (s *Skillz) Save(dir string) error {
	path := filepath.Join(dir, SkillzFile)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing %s: %w", SkillzFile, err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing %s: %w", SkillzFile, err)
	}
	return nil
}
