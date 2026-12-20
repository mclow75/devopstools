package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose  bool
	language string
)

var rootCmd = &cobra.Command{
	Use:   "getsize",
	Short: "A simple directory size checker CLI tool",
	Long: `getsize is a single-command CLI tool build with Cobra.

It scan a local directory to display the size of files, and can
optionally hightlight files that exeed a specified size threshold.

Exaple usage:
getsize scan --path ./project
getsize scan --path /var/log --highlight 50`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			fmt.Println("Verbose mode enabled.")
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
}
