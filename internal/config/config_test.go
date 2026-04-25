package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cstavro/spm/internal/config"
)

// ---------------------------------------------------------------------------
// Skillz Load / Save
// ---------------------------------------------------------------------------

func TestLoad_FileNotExist(t *testing.T) {
	tmp := t.TempDir()
	s, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("expected no error when spm.json absent, got %v", err)
	}
	if s == nil || s.Skills == nil {
		t.Fatal("expected non-nil Skillz with initialised map")
	}
	if len(s.Skills) != 0 {
		t.Errorf("expected empty skills map, got %d entries", len(s.Skills))
	}
}

func TestLoad_ValidFile(t *testing.T) {
	tmp := t.TempDir()
	content := `{
		"skills": {
			"my-skill": {"source": "github:owner/repo", "version": "v1.0.0"},
			"other":    {"source": "./local"}
		}
	}`
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	s, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s.Skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(s.Skills))
	}
	e := s.Skills["my-skill"]
	if e.Source != "github:owner/repo" || e.Version != "v1.0.0" {
		t.Errorf("unexpected entry: %+v", e)
	}
}

func TestLoad_InvalidJSON(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(`{bad json`), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := config.Load(tmp)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestLoad_NullSkillsField(t *testing.T) {
	// Skills field is explicitly null — should still return an empty map.
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spm.json"), []byte(`{"skills": null}`), 0644); err != nil {
		t.Fatal(err)
	}
	s, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Skills == nil {
		t.Error("expected non-nil skills map for null JSON field")
	}
}

func TestSave_RoundTrip(t *testing.T) {
	tmp := t.TempDir()
	s := &config.Skillz{
		Skills: map[string]config.SkillEntry{
			"foo": {Source: "github:a/b", Version: "v2.0"},
			"bar": {Source: "./local"},
		},
	}
	if err := s.Save(tmp); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("Load after Save failed: %v", err)
	}
	if len(loaded.Skills) != 2 {
		t.Fatalf("expected 2 skills after round-trip, got %d", len(loaded.Skills))
	}
	if loaded.Skills["foo"].Source != "github:a/b" {
		t.Errorf("unexpected source: %q", loaded.Skills["foo"].Source)
	}
}

func TestSave_ProducesValidJSON(t *testing.T) {
	tmp := t.TempDir()
	s := &config.Skillz{
		Skills: map[string]config.SkillEntry{
			"x": {Source: "github:o/r"},
		},
	}
	if err := s.Save(tmp); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(tmp, "spm.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Errorf("saved file is not valid JSON: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Lock LoadLock / Save
// ---------------------------------------------------------------------------

func TestLoadLock_FileNotExist(t *testing.T) {
	tmp := t.TempDir()
	l, err := config.LoadLock(tmp)
	if err != nil {
		t.Fatalf("expected no error when spm.lock.json absent, got %v", err)
	}
	if l == nil || l.Skills == nil {
		t.Fatal("expected non-nil Lock with initialised map")
	}
	if len(l.Skills) != 0 {
		t.Errorf("expected empty skills map, got %d entries", len(l.Skills))
	}
}

func TestLoadLock_ValidFile(t *testing.T) {
	tmp := t.TempDir()
	content := `{
		"skills": {
			"my-skill": {
				"source": "github:owner/repo",
				"version": "v1.0.0",
				"resolved_version": "v1.0.0",
				"commit": "abc123",
				"files": ["SKILL.md"]
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(tmp, "spm.lock.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	l, err := config.LoadLock(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	entry, ok := l.Skills["my-skill"]
	if !ok {
		t.Fatal("expected my-skill in lock")
	}
	if entry.Commit != "abc123" {
		t.Errorf("unexpected commit: %q", entry.Commit)
	}
	if len(entry.Files) != 1 || entry.Files[0] != "SKILL.md" {
		t.Errorf("unexpected files: %v", entry.Files)
	}
}

func TestLoadLock_InvalidJSON(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spm.lock.json"), []byte(`not json`), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := config.LoadLock(tmp)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestLoadLock_NullSkillsField(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "spm.lock.json"), []byte(`{"skills": null}`), 0644); err != nil {
		t.Fatal(err)
	}
	l, err := config.LoadLock(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if l.Skills == nil {
		t.Error("expected non-nil skills map for null JSON field")
	}
}

func TestLockSave_RoundTrip(t *testing.T) {
	tmp := t.TempDir()
	l := &config.Lock{
		Skills: map[string]config.LockEntry{
			"skill-a": {
				Source:          "github:o/r",
				Version:         "v1",
				ResolvedVersion: "v1.2.3",
				Commit:          "deadbeef",
				Files:           []string{"SKILL.md", "run.sh"},
			},
			"skill-b": {
				Source:      "./local",
				ContentHash: "aabbcc",
				Files:       []string{"file.txt"},
			},
		},
	}
	if err := l.Save(tmp); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := config.LoadLock(tmp)
	if err != nil {
		t.Fatalf("LoadLock after Save failed: %v", err)
	}
	if len(loaded.Skills) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(loaded.Skills))
	}
	a := loaded.Skills["skill-a"]
	if a.Commit != "deadbeef" {
		t.Errorf("commit mismatch: %q", a.Commit)
	}
	if a.ResolvedVersion != "v1.2.3" {
		t.Errorf("resolved_version mismatch: %q", a.ResolvedVersion)
	}
	b := loaded.Skills["skill-b"]
	if b.ContentHash != "aabbcc" {
		t.Errorf("content_hash mismatch: %q", b.ContentHash)
	}
}

func TestLockSave_ProducesValidJSON(t *testing.T) {
	tmp := t.TempDir()
	l := &config.Lock{
		Skills: map[string]config.LockEntry{
			"x": {Source: "github:o/r", Files: []string{"f.md"}},
		},
	}
	if err := l.Save(tmp); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(tmp, "spm.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Errorf("saved lock file is not valid JSON: %v", err)
	}
}
