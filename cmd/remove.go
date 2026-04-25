package cmd

import (
	"fmt"
	"os"

	"github.com/cstavro/spm/internal/config"
	"github.com/cstavro/spm/internal/installer"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <name>",
	Aliases: []string{"rm"},
	Short:   "Remove a skill",
	Long:    `Remove a skill from spm.json, delete its files from .agents/skills/, and update the lock file.`,
	Args:    cobra.ExactArgs(1),
	RunE:    runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemove(cmd *cobra.Command, args []string) error {
	name := args[0]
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

	if _, exists := spm.Skills[name]; !exists {
		return fmt.Errorf("skill %q not found in spm.json", name)
	}

	if err := installer.Uninstall(projectDir, name); err != nil {
		return err
	}

	delete(spm.Skills, name)
	delete(lock.Skills, name)

	if err := spm.Save(projectDir); err != nil {
		return err
	}
	if err := lock.Save(projectDir); err != nil {
		return err
	}

	fmt.Printf("  removed %s\n", name)
	return nil
}
