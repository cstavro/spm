package cmd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/cstavro/spm/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List installed skills",
	Long:    `List all skills declared in spm.json along with their resolved version and source.`,
	Args:    cobra.NoArgs,
	RunE:    runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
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

	if len(spm.Skills) == 0 {
		fmt.Println("No skills declared in spm.json.")
		return nil
	}

	names := make([]string, 0, len(spm.Skills))
	for name := range spm.Skills {
		names = append(names, name)
	}
	sort.Strings(names)

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSOURCE\tVERSION\tCOMMIT\tFILES")
	fmt.Fprintln(w, "----\t------\t-------\t------\t-----")

	for _, name := range names {
		entry := spm.Skills[name]
		version := entry.Version
		if version == "" {
			version = "(latest)"
		}
		commit := ""
		files := 0
		if le, ok := lock.Skills[name]; ok {
			if le.ResolvedVersion != "" {
				version = le.ResolvedVersion
			}
			commit = le.Commit
			if len(commit) > 8 {
				commit = commit[:8]
			}
			files = len(le.Files)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", name, entry.Source, version, commit, files)
	}
	w.Flush()
	return nil
}
