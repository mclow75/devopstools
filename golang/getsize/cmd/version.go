package cmd

import (
	"github.com/mclow75/go-getsize-cli/internal/i18n"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version",
	Run: func(cmd *cobra.Command, args []string) {
		i18n.P.Printf("App Version: %s\n", "0.0.1")
	},
}
