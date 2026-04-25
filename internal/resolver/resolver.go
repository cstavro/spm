package resolver

import (
	"github.com/cstavro/spm/internal/config"
)

// ResolvedSkill contains everything needed to install a skill.
type ResolvedSkill struct {
	// Name is the skill's key from spm.json.
	Name string
	// LockEntry is the fully-resolved lock record.
	LockEntry config.LockEntry
	// Files maps relative destination paths to their source absolute paths (local)
	// or to temp extracted paths (github). The installer copies these into place.
	Files map[string]string
	// TmpDir is an optional temporary directory created during resolution
	// (e.g. GitHub tarball extraction). The installer removes it after copying.
	TmpDir string
	// Skipped is true when the existing installation is already up to date and
	// no files need to be copied. The installer and lock writer should no-op.
	Skipped bool
}

// Resolver can resolve a skill entry into a ResolvedSkill ready for installation.
type Resolver interface {
	// Resolve fetches / inspects the skill and returns a ResolvedSkill.
	// projectDir is the directory containing spm.json and is used to locate
	// already-installed skill files for skip-optimisation checks.
	// forceLatest ignores any existing lock entry and resolves the newest version.
	Resolve(projectDir, name string, entry config.SkillEntry, existing *config.LockEntry, forceLatest bool) (*ResolvedSkill, error)
}
