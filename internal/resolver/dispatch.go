package resolver

import (
	"fmt"
	"strings"

	"github.com/cstavro/spm/internal/config"
)

// For returns the appropriate Resolver for the given source string.
func For(source string) (Resolver, error) {
	switch {
	case strings.HasPrefix(source, "github:"):
		return NewGitHubResolver(), nil
	case strings.HasPrefix(source, "./") || strings.HasPrefix(source, "../") || strings.HasPrefix(source, "/") || strings.HasPrefix(source, "~/"):
		return NewLocalResolver(), nil
	default:
		return nil, fmt.Errorf("unknown source scheme in %q: use 'github:owner/repo' or a local path", source)
	}
}

// ResolveOne is a convenience wrapper.
func ResolveOne(projectDir, name string, entry config.SkillEntry, existing *config.LockEntry, forceLatest bool) (*ResolvedSkill, error) {
	r, err := For(entry.Source)
	if err != nil {
		return nil, err
	}
	return r.Resolve(projectDir, name, entry, existing, forceLatest)
}
