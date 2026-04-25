package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/installer"
	"github.com/cstavro/spm/internal/resolver"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [name]",
	Short: "Update one or all skills to the latest version",
	Long: `Update re-resolves skills, ignoring the current lock file entries,
and installs the latest matching version. If a version is pinned in spm.json
the same version is re-fetched; omit the version to track the latest tag.

If no name is given all skills are updated.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	projectDir, err := config.FindProjectDir(cwd)
	if err != nil {
		return err
	}

	spm, err := config.Load(projectDir)
	if err != nil {
		return err
	}
	lock, err := config.LoadLock(projectDir)
	if err != nil {
		return err
	}

	targets := make(map[string]config.SkillEntry)
	if len(args) == 1 {
		name := args[0]
		entry, ok := spm.Skills[name]
		if !ok {
			return fmt.Errorf("skill %q not found in spm.json", name)
		}
		targets[name] = entry
	} else {
		targets = spm.Skills
	}

	if len(targets) == 0 {
		fmt.Println("No skills to update.")
		return nil
	}

	for name, entry := range targets {
		fmt.Printf("  updating %s ...\n", name)
		resolved, err := resolver.ResolveOne(projectDir, name, entry, nil, true)
		if err != nil {
			return fmt.Errorf("skill %q: %w", name, err)
		}

		if err := installer.Install(projectDir, resolved); err != nil {
			return fmt.Errorf("skill %q: %w", name, err)
		}
		lock.Skills[name] = resolved.LockEntry
		fmt.Printf("  updated %s -> %s\n", name, filepath.Join(installer.SkillsDir, name))
	}

	if err := lock.Save(projectDir); err != nil {
		return err
	}
	fmt.Println("Done.")
	return nil
}
