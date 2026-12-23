package cmd

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/ui"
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
		plain := viper.GetBool("plain")
		t := ui.NewTheme(plain)
		w := t.Writer(cmd.OutOrStdout())

		rows := [][]string{{"RULE", "SCOPE", "RECOMMENDED", "STATUS", "DESCRIPTION"}}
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
			rows = append(rows, []string{m.ID, scope(r), m.DefaultSeverity.String(), status(m), m.Description})
		}

		widths := make([]int, len(rows[0]))
		for _, row := range rows {
			for i, cell := range row {
				widths[i] = max(widths[i], len(cell))
			}
		}
		for n, row := range rows {
			cells := make([]string, len(row))
			for i, cell := range row {
				if i < len(row)-1 {
					cell = ui.Pad(cell, widths[i])
				}
				cells[i] = t.Render(cellStyle(t, n == 0, i, row[i]), cell)
			}
			fmt.Fprintln(w, strings.TrimRight(strings.Join(cells, "  "), " "))
		}

		summary := fmt.Sprintf("%d of %d rules implemented", done, total)
		fmt.Fprintf(w, "\n%s\n", t.Render(t.Bold, summary))
		return nil
	},
}

// cellStyle picks the style for a cell of the rules table.
func cellStyle(t ui.Theme, header bool, col int, value string) lipgloss.Style {
	switch {
	case header:
		return t.Bold
	case col == 0:
		return lipgloss.NewStyle()
	case col == 2 && value == lint.SeverityError.String():
		return t.Error
	case col == 2 && value == lint.SeverityWarn.String():
		return t.Warn
	case col == 3 && value == "ready":
		return t.OK
	}
	return t.Faint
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
