package resolver

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cstavro/spm/internal/config"
)

// GitHubResolver resolves skills from GitHub repositories.
// Source format: "github:owner/repo[/subdir]"
type GitHubResolver struct {
	token   string
	apiBase string // base URL for GitHub API, defaults to https://api.github.com
}

func NewGitHubResolver() *GitHubResolver {
	r := &GitHubResolver{apiBase: "https://api.github.com"}
	r.token = r.resolveToken()
	return r
}

// NewGitHubResolverWithBase creates a GitHubResolver with a custom API base
// URL. Intended for testing with a local httptest server.
func NewGitHubResolverWithBase(apiBase string) *GitHubResolver {
	return &GitHubResolver{apiBase: apiBase}
}

func (r *GitHubResolver) resolveToken() string {
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t
	}
	// Fall back to `gh auth token`
	out, err := exec.Command("gh", "auth", "token").Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}
	return ""
}

// parseSource parses "github:owner/repo[/sub/dir]" into components.
func parseSource(source string) (owner, repo, subdir string, err error) {
	trimmed := strings.TrimPrefix(source, "github:")
	parts := strings.SplitN(trimmed, "/", 3)
	if len(parts) < 2 {
		return "", "", "", fmt.Errorf("invalid github source %q: expected github:owner/repo[/subdir]", source)
	}
	owner = parts[0]
	repo = parts[1]
	if len(parts) == 3 {
		subdir = parts[2]
	}
	return
}

func (r *GitHubResolver) Resolve(projectDir, name string, entry config.SkillEntry, existing *config.LockEntry, forceLatest bool) (*ResolvedSkill, error) {
	owner, repo, subdir, err := parseSource(entry.Source)
	if err != nil {
		return nil, err
	}

	ref := entry.Version

	// If not forcing latest and lock already pins a commit, reuse it.
	if !forceLatest && existing != nil && existing.Commit != "" {
		if ref == "" || ref == existing.ResolvedVersion || ref == existing.Commit {
			ref = existing.Commit
		}
	}

	// If no ref, resolve the latest tag from GitHub.
	if ref == "" {
		ref, err = r.resolveLatestTag(owner, repo)
		if err != nil {
			// Fall back to default branch HEAD.
			ref = "HEAD"
		}
	}

	// Resolve tag/ref to a commit SHA.
	commit, err := r.resolveCommit(owner, repo, ref)
	if err != nil {
		return nil, fmt.Errorf("resolving commit for %s/%s@%s: %w", owner, repo, ref, err)
	}

	// If lock is current, not forced, and the skill is already installed on disk, skip re-download.
	if !forceLatest && existing != nil && existing.Commit == commit && len(existing.Files) > 0 {
		installDir := filepath.Join(projectDir, ".agents", "skills", name)
		allPresent := true
		for _, f := range existing.Files {
			if _, err := os.Stat(filepath.Join(installDir, f)); err != nil {
				allPresent = false
				break
			}
		}
		if allPresent {
			files := make(map[string]string)
			for _, f := range existing.Files {
				files[f] = filepath.Join(installDir, f)
			}
			return &ResolvedSkill{
				Name:      name,
				LockEntry: *existing,
				Files:     files,
				Skipped:   true,
			}, nil
		}
	}

	// Download tarball and extract subdir into a temp directory.
	tmpDir, relPaths, err := r.downloadAndExtract(owner, repo, commit, subdir)
	if err != nil {
		return nil, fmt.Errorf("downloading %s/%s: %w", owner, repo, err)
	}

	files := make(map[string]string)
	for _, rel := range relPaths {
		files[rel] = filepath.Join(tmpDir, rel)
	}

	resolvedVersion := ref
	if resolvedVersion == "HEAD" {
		resolvedVersion = commit
	}

	lockEntry := config.LockEntry{
		Source:          entry.Source,
		Version:         entry.Version,
		ResolvedVersion: resolvedVersion,
		Commit:          commit,
		Files:           relPaths,
	}

	return &ResolvedSkill{
		Name:      name,
		LockEntry: lockEntry,
		Files:     files,
		TmpDir:    tmpDir,
	}, nil
}

func (r *GitHubResolver) apiGet(url string, dest interface{}) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API %s: %s", resp.Status, string(body))
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func (r *GitHubResolver) resolveLatestTag(owner, repo string) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/releases/latest", r.apiBase, owner, repo)
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := r.apiGet(url, &release); err != nil {
		// Try listing tags instead.
		var tags []struct {
			Name string `json:"name"`
		}
		tagsURL := fmt.Sprintf("%s/repos/%s/%s/tags?per_page=1", r.apiBase, owner, repo)
		if err2 := r.apiGet(tagsURL, &tags); err2 != nil || len(tags) == 0 {
			return "", fmt.Errorf("no releases or tags found for %s/%s", owner, repo)
		}
		return tags[0].Name, nil
	}
	if release.TagName == "" {
		return "", fmt.Errorf("no release tag found for %s/%s", owner, repo)
	}
	return release.TagName, nil
}

func (r *GitHubResolver) resolveCommit(owner, repo, ref string) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/commits/%s", r.apiBase, owner, repo, ref)
	var commit struct {
		SHA string `json:"sha"`
	}
	if err := r.apiGet(url, &commit); err != nil {
		return "", err
	}
	return commit.SHA, nil
}

// downloadAndExtract downloads the tarball for owner/repo@commit, extracts
// the subdir (if any) into a temp directory, and returns the temp dir path
// along with the relative file list.
func (r *GitHubResolver) downloadAndExtract(owner, repo, commit, subdir string) (string, []string, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/tarball/%s", r.apiBase, owner, repo, commit)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", nil, err
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return "", nil, fmt.Errorf("GitHub tarball %s: %s", resp.Status, string(body))
	}

	tmpDir, err := os.MkdirTemp("", "spm-*")
	if err != nil {
		return "", nil, err
	}

	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		os.RemoveAll(tmpDir)
		return "", nil, fmt.Errorf("gzip reader: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)

	// GitHub tarballs have a top-level directory like "owner-repo-<sha>/"
	// We strip that prefix, then optionally strip the subdir prefix.
	var topPrefix string
	var relPaths []string

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			os.RemoveAll(tmpDir)
			return "", nil, fmt.Errorf("reading tarball: %w", err)
		}

		// Skip PAX header entries and other special entries.
		if hdr.Typeflag == tar.TypeXGlobalHeader || hdr.Typeflag == tar.TypeXHeader {
			continue
		}

		// Determine the top-level prefix from the first real entry.
		if topPrefix == "" {
			parts := strings.SplitN(hdr.Name, "/", 2)
			topPrefix = parts[0] + "/"
		}

		// Strip the top-level prefix.
		rel := strings.TrimPrefix(hdr.Name, topPrefix)
		if rel == "" {
			continue
		}

		// If a subdir is specified, filter to only that subtree.
		if subdir != "" {
			subdirPrefix := strings.TrimSuffix(subdir, "/") + "/"
			if !strings.HasPrefix(rel, subdirPrefix) {
				continue
			}
			rel = strings.TrimPrefix(rel, subdirPrefix)
			if rel == "" {
				continue
			}
		}

		destPath := filepath.Join(tmpDir, filepath.FromSlash(rel))

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(destPath, 0755); err != nil {
				os.RemoveAll(tmpDir)
				return "", nil, err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
				os.RemoveAll(tmpDir)
				return "", nil, err
			}
			f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0755|0644)
			if err != nil {
				os.RemoveAll(tmpDir)
				return "", nil, err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				os.RemoveAll(tmpDir)
				return "", nil, err
			}
			f.Close()
			relPaths = append(relPaths, filepath.ToSlash(rel))
		}
	}

	sort.Strings(relPaths)
	return tmpDir, relPaths, nil
}
