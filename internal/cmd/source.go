package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/jiangliuhong/db-query-cli/internal/config"
	"github.com/jiangliuhong/db-query-cli/internal/output"
)

func addSourceCommands(root *cobra.Command) {
	root.AddCommand(newSourcesCommand())

	sourceCmd := &cobra.Command{
		Use:   "source",
		Short: "Inspect one configured source",
	}
	sourceCmd.AddCommand(newSourceGetCommand())
	root.AddCommand(sourceCmd)
}

func newSourcesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "sources",
		Short: "List configured data sources",
		RunE: func(cmd *cobra.Command, args []string) error {
			sources, err := loadSources()
			if err != nil {
				renderCommandError(cmd, err)
				return err
			}

			redacted := make([]config.RedactedSource, 0, len(sources))
			for _, name := range sortedSourceNames(sources) {
				redacted = append(redacted, config.Redact(name, sources[name]))
			}

			if outputFormat == "json" {
				return output.RenderJSON(cmd.OutOrStdout(), output.Success(redacted, nil, nil))
			}

			rows := make([][]string, 0, len(redacted))
			for _, source := range redacted {
				rows = append(rows, []string{source.Name, source.Type, source.Origin})
			}
			return output.RenderTable(cmd.OutOrStdout(), []string{"NAME", "TYPE", "ORIGIN"}, rows)
		},
	}
}

func newSourceGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get <name>",
		Short: "Show a redacted source definition",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sources, err := loadSources()
			if err != nil {
				renderCommandError(cmd, err)
				return err
			}

			resolved, err := config.GetSource(sources, args[0])
			if err != nil {
				renderCommandError(cmd, err)
				return err
			}
			redacted := config.Redact(args[0], resolved)

			if outputFormat == "json" {
				return output.RenderJSON(cmd.OutOrStdout(), output.Success(redacted, map[string]any{
					"source":      redacted.Name,
					"source_type": redacted.Type,
				}, nil))
			}

			return output.RenderDetails(cmd.OutOrStdout(), [][2]string{
				{"Name", redacted.Name},
				{"Type", redacted.Type},
				{"Host", redacted.Host},
				{"Port", strconv.Itoa(redacted.Port)},
				{"Database", redacted.Database},
				{"User", redacted.User},
				{"Origin", redacted.Origin},
				{"HasPassword", strconv.FormatBool(redacted.HasPassword)},
				{"HasDSN", strconv.FormatBool(redacted.HasDSN)},
			})
		},
	}
}

func loadSources() (map[string]config.ResolvedSource, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("resolve working directory: %w", err)
	}
	return config.LoadResolved(config.DefaultGlobalPath(home), config.DefaultLocalPath(cwd))
}

func renderCommandError(cmd *cobra.Command, err error) {
	if outputFormat != "json" {
		return
	}
	_ = output.RenderJSON(cmd.OutOrStdout(), output.Failure(err, nil, nil))
}

func sortedSourceNames(sources map[string]config.ResolvedSource) []string {
	names := make([]string, 0, len(sources))
	for name := range sources {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
