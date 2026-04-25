package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const LockFile = "spm.lock.json"

// LockEntry records the exact resolved state of an installed skill.
type LockEntry struct {
	Source          string `json:"source"`
	Version         string `json:"version,omitempty"`
	ResolvedVersion string `json:"resolved_version,omitempty"`
	Commit          string `json:"commit,omitempty"`
	// ContentHash is used for local sources (SHA-256 of the directory tree).
	ContentHash string   `json:"content_hash,omitempty"`
	Files       []string `json:"files"`
}

// Lock is the in-memory representation of spm.lock.json.
type Lock struct {
	Skills map[string]LockEntry `json:"skills"`
}

// LoadLock reads spm.lock.json from the given directory.
func LoadLock(dir string) (*Lock, error) {
	path := filepath.Join(dir, LockFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Lock{Skills: make(map[string]LockEntry)}, nil
		}
		return nil, fmt.Errorf("reading %s: %w", LockFile, err)
	}
	var l Lock
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", LockFile, err)
	}
	if l.Skills == nil {
		l.Skills = make(map[string]LockEntry)
	}
	return &l, nil
}

// Save writes spm.lock.json to the given directory.
func (l *Lock) Save(dir string) error {
	path := filepath.Join(dir, LockFile)
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing %s: %w", LockFile, err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing %s: %w", LockFile, err)
	}
	return nil
}
