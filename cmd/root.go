package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "spm",
	Short: "Skills Package Manager",
	Long: `spm (Skills Package Manager) is a package manager for AI agent skills.

It reads from spm.json to install, update, and manage skills
in the .agents/skills/ directory of your project.`,
}

// InitVersion sets the version string reported by --version and spm version.
// Called from main with the value injected at build time via -X main.version.
func InitVersion(v string) {
	rootCmd.Version = v
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
