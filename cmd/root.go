// Package cmd implements the root command for lead-hunter CLI.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command.
var rootCmd = &cobra.Command{
	Use:   "lead-hunter",
	Short: "Find businesses without websites for lead generation",
	Long: `Lead Hunter is a CLI tool for website agencies to find potential 
clients — businesses that don't have a website yet.

It searches business directories, checks which businesses lack a website,
and exports the results to CSV for follow-up.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
