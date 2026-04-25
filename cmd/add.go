package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/installer"
	"github.com/cstavro/spm/internal/resolver"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <source>[@version] [name]",
	Short: "Add a skill and install it",
	Long: `Add a skill to spm.json, resolve it, install it, and update the lock file.

Source formats:
  github:owner/repo[@version]
  github:owner/repo/subdir[@version]
  ./path/to/local/skill

The optional name argument overrides the derived skill name.
Version can be appended with @ directly after the source string.

Examples:
  spm add github:opencode-ai/skills/bash-tools@v1.0.0
  spm add ./my-local-skill my-skill
`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	projectDir, err := config.FindProjectDir(cwd)
	if err != nil {
		return err
	}

	sourceArg := args[0]
	var version string

	// Split version from source: "github:owner/repo@v1.0" or "./local@ignored"
	// Only split on last @ to handle github: prefix safely.
	if idx := strings.LastIndex(sourceArg, "@"); idx != -1 {
		// Make sure the @ isn't part of a path component before github:
		candidate := sourceArg[idx+1:]
		if !strings.Contains(candidate, "/") {
			version = candidate
			sourceArg = sourceArg[:idx]
		}
	}

	// Derive a default name from the source.
	name := deriveSkillName(sourceArg)
	if len(args) == 2 {
		name = args[1]
	}
	if name == "" {
		return fmt.Errorf("could not derive skill name from source %q; provide an explicit name", args[0])
	}

	spm, err := config.Load(projectDir)
	if err != nil {
		return err
	}
	lock, err := config.LoadLock(projectDir)
	if err != nil {
		return err
	}

	if _, exists := spm.Skills[name]; exists {
		return fmt.Errorf("skill %q already exists in spm.json; use 'spm update %s' to update it", name, name)
	}

	entry := config.SkillEntry{Source: sourceArg, Version: version}

	fmt.Printf("  resolving %s ...\n", name)
	resolved, err := resolver.ResolveOne(projectDir, name, entry, nil, true)
	if err != nil {
		return fmt.Errorf("skill %q: %w", name, err)
	}

	if err := installer.Install(projectDir, resolved); err != nil {
		return fmt.Errorf("skill %q: %w", name, err)
	}

	spm.Skills[name] = entry
	lock.Skills[name] = resolved.LockEntry

	if err := spm.Save(projectDir); err != nil {
		return err
	}
	if err := lock.Save(projectDir); err != nil {
		return err
	}

	fmt.Printf("  added %s -> %s\n", name, filepath.Join(installer.SkillsDir, name))
	return nil
}

// deriveSkillName picks the last non-empty path segment of the source,
// stripping the "github:" prefix.
func deriveSkillName(source string) string {
	s := strings.TrimPrefix(source, "github:")
	// Use the last segment.
	parts := strings.Split(strings.TrimSuffix(s, "/"), "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" {
			return parts[i]
		}
	}
	return ""
}
