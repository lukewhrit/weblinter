package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/lukewhrit/weblinter/internal/lint"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "List available rules and their status",
	Long: `List every built-in rule with its category, its severity in the
"recommended" preset, and whether it is implemented yet.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		category, _ := cmd.Flags().GetString("category")
		todo, _ := cmd.Flags().GetBool("todo")

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "RULE\tSCOPE\tRECOMMENDED\tSTATUS\tDESCRIPTION")
		var total, done int
		for _, r := range lint.All() {
			m := r.Meta()
			if category != "" && string(m.Category) != category {
				continue
			}
			total++
			if m.Implemented {
				done++
				if todo {
					continue
				}
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", m.ID, scope(r), m.DefaultSeverity, status(m), m.Description)
		}
		if err := w.Flush(); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "\n%d of %d rules implemented\n", done, total)
		return nil
	},
}

func scope(r lint.Rule) string {
	if _, ok := r.(lint.SiteRule); ok {
		return "site"
	}
	return "page"
}

func status(m lint.Meta) string {
	if m.Implemented {
		return "ready"
	}
	return "todo"
}

func init() {
	rulesCmd.Flags().String("category", "", "only list rules in this category")
	rulesCmd.Flags().Bool("todo", false, "only list rules that are not implemented yet")
	rootCmd.AddCommand(rulesCmd)
}
