package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var category string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List algorithms",
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(50)
			algos, err := a.client.List(cmd.Context(), category, limit)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(algos, len(algos))
		},
	}

	cmd.Flags().StringVar(&category, "category", "", "filter by category name")
	return cmd
}
