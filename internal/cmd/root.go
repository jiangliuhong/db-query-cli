package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/jiangliuhong/db-query-cli/internal/apperr"
)

var (
	sourceName   string
	outputFormat string
	jsonOutput   bool
)

func Execute() {
	if err := NewRootCommand(os.Stdout, os.Stderr).Execute(); err != nil {
		appErr := apperr.FromError(err)
		fmt.Fprintln(os.Stderr, appErr.Message)
		os.Exit(appErr.ExitCode)
	}
}

func NewRootCommand(stdout, stderr io.Writer) *cobra.Command {
	sourceName = ""
	outputFormat = "human"
	jsonOutput = false

	rootCmd := &cobra.Command{
		Use:           "db-query-cli",
		Short:         "Agent-safe database metadata and query CLI",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if jsonOutput {
				outputFormat = "json"
			}
			if outputFormat != "human" && outputFormat != "json" {
				return apperr.Usage("format must be one of: human, json")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)
	rootCmd.PersistentFlags().StringVarP(&sourceName, "source", "s", "", "Named data source")
	rootCmd.PersistentFlags().StringVar(&outputFormat, "format", "human", "Output format: human or json")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Shortcut for --format json")

	addSourceCommands(rootCmd)

	return rootCmd
}
