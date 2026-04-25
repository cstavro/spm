package resolver_test

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/resolver"
)

// ---------------------------------------------------------------------------
// parseSource (tested indirectly via Resolve error cases)
// ---------------------------------------------------------------------------

func TestGitHubResolve_InvalidSource(t *testing.T) {
	r := resolver.NewGitHubResolverWithBase("http://unused")
	entry := config.SkillEntry{Source: "github:onlyone"} // missing repo
	_, err := r.Resolve(t.TempDir(), "x", entry, nil, false)
	if err == nil {
		t.Fatal("expected error for invalid source (no repo), got nil")
	}
}

// ---------------------------------------------------------------------------
// Fake GitHub API server helpers
// ---------------------------------------------------------------------------

const fakeCommitSHA = "aaabbbcccddd1234567890123456789012345678"
const fakeTag = "v1.2.3"

// makeTarball builds an in-memory .tar.gz with entries prefixed by topDir.
func makeTarball(topDir string, files map[string]string) []byte {
	bw := &memWriter{}
	gz := gzip.NewWriter(bw)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		hdr := &tar.Header{
			Name:     topDir + "/" + name,
			Typeflag: tar.TypeReg,
			Size:     int64(len(content)),
			Mode:     0644,
		}
		_ = tw.WriteHeader(hdr)
		_, _ = tw.Write([]byte(content))
	}
	_ = tw.Close()
	_ = gz.Close()
	return bw.buf
}

type memWriter struct{ buf []byte }

func (m *memWriter) Write(p []byte) (int, error) {
	m.buf = append(m.buf, p...)
	return len(p), nil
}

// newFakeGitHubServer starts an httptest server that serves the minimum GitHub
// API surface used by GitHubResolver.
func newFakeGitHubServer(t *testing.T, tarFiles map[string]string) *httptest.Server {
	t.Helper()
	topDir := "owner-repo-abc"
	tarball := makeTarball(topDir, tarFiles)

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case strings.HasSuffix(p, "/releases/latest"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"tag_name": fakeTag})

		case strings.Contains(p, "/commits/"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": fakeCommitSHA})

		case strings.Contains(p, "/tarball/"):
			w.Header().Set("Content-Type", "application/x-gzip")
			_, _ = w.Write(tarball)

		default:
			http.NotFound(w, r)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// ---------------------------------------------------------------------------
// GitHubResolver.Resolve tests
// ---------------------------------------------------------------------------

func TestGitHubResolve_BasicDownload(t *testing.T) {
	files := map[string]string{
		"SKILL.md":  "# hello",
		"script.sh": "#!/bin/sh",
	}
	srv := newFakeGitHubServer(t, files)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: "github:owner/repo"}

	resolved, err := r.Resolve(t.TempDir(), "my-skill", entry, nil, true)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.Name != "my-skill" {
		t.Errorf("name = %q, want %q", resolved.Name, "my-skill")
	}
	if resolved.LockEntry.Commit != fakeCommitSHA {
		t.Errorf("commit = %q, want %q", resolved.LockEntry.Commit, fakeCommitSHA)
	}
	if len(resolved.Files) != 2 {
		t.Errorf("expected 2 files, got %d: %v", len(resolved.Files), resolved.Files)
	}
	if resolved.TmpDir == "" {
		t.Error("expected non-empty TmpDir")
	}
}

func TestGitHubResolve_WithSubdir(t *testing.T) {
	// Tarball has files both inside and outside the subdir.
	files := map[string]string{
		"myskill/SKILL.md": "# subdir skill",
		"myskill/run.sh":   "#!/bin/sh",
		"other/unrelated":  "ignore me",
	}
	srv := newFakeGitHubServer(t, files)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: "github:owner/repo/myskill"}

	resolved, err := r.Resolve(t.TempDir(), "myskill", entry, nil, true)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	// Only files inside myskill/ should be included, stripped of the prefix.
	if len(resolved.Files) != 2 {
		t.Errorf("expected 2 files (subdir only), got %d: %v", len(resolved.Files), resolved.Files)
	}
	for rel := range resolved.Files {
		if strings.HasPrefix(rel, "myskill/") || strings.HasPrefix(rel, "other/") {
			t.Errorf("file key should be stripped of subdir prefix, got %q", rel)
		}
	}
}

func TestGitHubResolve_SkipWhenFilesPresent(t *testing.T) {
	// When the lock commit matches and all files are on disk, no tarball download.
	projectDir := t.TempDir()

	// Pre-install the skill file.
	skillDir := filepath.Join(projectDir, ".agents", "skills", "cached-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("cached"), 0644); err != nil {
		t.Fatal(err)
	}

	existing := &config.LockEntry{
		Source: "github:owner/repo",
		Commit: fakeCommitSHA,
		Files:  []string{"SKILL.md"},
	}

	tarballCalled := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case strings.Contains(p, "/commits/"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": fakeCommitSHA})
		case strings.Contains(p, "/tarball/"):
			tarballCalled = true
			http.Error(w, "should not be called", http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	// Pin to exact commit so resolveLatestTag is skipped.
	entry := config.SkillEntry{Source: "github:owner/repo", Version: fakeCommitSHA}
	r := resolver.NewGitHubResolverWithBase(srv.URL)
	resolved, err := r.Resolve(projectDir, "cached-skill", entry, existing, false)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if tarballCalled {
		t.Error("tarball endpoint was called on skip path; expected skip")
	}
	if resolved.TmpDir != "" {
		t.Errorf("expected empty TmpDir on skip path, got %q", resolved.TmpDir)
	}
}

func TestGitHubResolve_PinnedVersion(t *testing.T) {
	files := map[string]string{"SKILL.md": "pinned"}
	srv := newFakeGitHubServer(t, files)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: "github:owner/repo", Version: fakeTag}

	resolved, err := r.Resolve(t.TempDir(), "pinned-skill", entry, nil, true)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.LockEntry.Version != fakeTag {
		t.Errorf("version = %q, want %q", resolved.LockEntry.Version, fakeTag)
	}
	if resolved.LockEntry.Commit != fakeCommitSHA {
		t.Errorf("commit = %q, want %q", resolved.LockEntry.Commit, fakeCommitSHA)
	}
}

func TestGitHubResolve_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: "github:owner/repo", Version: "v99"}
	_, err := r.Resolve(t.TempDir(), "fail", entry, nil, true)
	if err == nil {
		t.Fatal("expected error from API 404, got nil")
	}
}

func TestGitHubResolve_LockEntryFields(t *testing.T) {
	files := map[string]string{"SKILL.md": "hi"}
	srv := newFakeGitHubServer(t, files)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: "github:owner/repo", Version: fakeTag}

	resolved, err := r.Resolve(t.TempDir(), "skill", entry, nil, true)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	le := resolved.LockEntry
	if le.Source != "github:owner/repo" {
		t.Errorf("LockEntry.Source = %q", le.Source)
	}
	if le.ResolvedVersion != fakeTag {
		t.Errorf("LockEntry.ResolvedVersion = %q, want %q", le.ResolvedVersion, fakeTag)
	}
	if le.Commit != fakeCommitSHA {
		t.Errorf("LockEntry.Commit = %q", le.Commit)
	}
	if len(le.Files) == 0 {
		t.Error("LockEntry.Files must not be empty")
	}
}

// TestGitHubResolve_FallsBackToTagsWhenNoRelease verifies that when the
// releases/latest endpoint returns 404, the resolver falls back to listing
// tags and still succeeds.
func TestGitHubResolve_FallsBackToTagsWhenNoRelease(t *testing.T) {
	files := map[string]string{"SKILL.md": "content"}
	topDir := "owner-repo-abc"
	tarball := makeTarball(topDir, files)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case strings.HasSuffix(p, "/releases/latest"):
			http.Error(w, "no release", http.StatusNotFound)
		case strings.Contains(p, "/tags"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]map[string]string{{"name": fakeTag}})
		case strings.Contains(p, "/commits/"):
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"sha": fakeCommitSHA})
		case strings.Contains(p, "/tarball/"):
			_, _ = w.Write(tarball)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	r := resolver.NewGitHubResolverWithBase(srv.URL)
	entry := config.SkillEntry{Source: fmt.Sprintf("github:owner/repo")}
	resolved, err := r.Resolve(t.TempDir(), "s", entry, nil, true)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if resolved.LockEntry.ResolvedVersion != fakeTag {
		t.Errorf("expected tag fallback, got resolved_version=%q", resolved.LockEntry.ResolvedVersion)
	}
}
