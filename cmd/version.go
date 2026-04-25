package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the spm version",
	Long:  `Print the version of spm currently installed.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("spm " + rootCmd.Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
