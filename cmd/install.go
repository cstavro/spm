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

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install all skills from spm.json",
	Long: `Install reads spm.json and installs all declared skills into
.agents/skills/<name>/. Existing installations are skipped unless the lock
file is out of date.`,
	RunE: runInstall,
}

func init() {
	rootCmd.AddCommand(installCmd)
}

func runInstall(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	projectDir, err := config.FindProjectDir(cwd)
	if err != nil {
		return err
	}
	return installAll(projectDir, false)
}

// installAll performs the install for all skills in spm.json.
// forceLatest re-resolves all versions even if the lock is current.
func installAll(projectDir string, forceLatest bool) error {
	spm, err := config.Load(projectDir)
	if err != nil {
		return err
	}
	if len(spm.Skills) == 0 {
		fmt.Println("No skills declared in spm.json.")
		return nil
	}

	lock, err := config.LoadLock(projectDir)
	if err != nil {
		return err
	}

	changed := false
	for name, entry := range spm.Skills {
		existing, ok := lock.Skills[name]
		var existingPtr *config.LockEntry
		if ok {
			existingPtr = &existing
		}

		fmt.Printf("  resolving %s ...\n", name)
		resolved, err := resolver.ResolveOne(projectDir, name, entry, existingPtr, forceLatest)
		if err != nil {
			return fmt.Errorf("skill %q: %w", name, err)
		}

		if resolved.Skipped {
			fmt.Printf("  up to date %s\n", name)
			continue
		}

		if err := installer.Install(projectDir, resolved); err != nil {
			return fmt.Errorf("skill %q: %w", name, err)
		}
		lock.Skills[name] = resolved.LockEntry
		changed = true
		fmt.Printf("  installed %s -> %s\n", name, filepath.Join(installer.SkillsDir, name))
	}

	if changed {
		if err := lock.Save(projectDir); err != nil {
			return err
		}
	}
	fmt.Println("Done.")
	return nil
}
