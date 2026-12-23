/*
Copyright © 2026 Luke Whritenour <lukewhrit@proton.me>
*/
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/log/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/lukewhrit/weblinter/internal/config"
	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/report"
	_ "github.com/lukewhrit/weblinter/internal/rules" // registers built-in rules
	"github.com/lukewhrit/weblinter/internal/site"
	"github.com/lukewhrit/weblinter/internal/ui"
)

// Exit codes.
const (
	exitOK       = 0
	exitProblems = 1 // lint errors, or more warnings than --max-warnings
	exitUsage    = 2 // bad flags, bad config, unreadable build directory
)

// errProblemsFound signals that linting succeeded but the run should fail.
var errProblemsFound = errors.New("problems found")

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "weblinter [build-dir]",
	Short: "Test performance, accessibility, best practices, and SEO of your website",
	Long: `See how changes to your website impact performance, accessibility,
code quality, best practices, and SEO.

weblinter reads your site's build output (HTML, CSS, JS and images) from disk;
it does not run a server or fetch anything over the network. Pass the build
directory as an argument or set "root" in weblinter.json.

Exit codes: 0 no problems, 1 errors (or too many warnings), 2 usage or config error.`,
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		return initializeConfig(cmd)
	},
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		root := viper.GetString("root")
		if len(args) > 0 {
			root = args[0]
		}
		if root == "" {
			return cmd.Help()
		}
		return runLint(cmd, root)
	},
}

func runLint(cmd *cobra.Command, root string) error {
	formatter, err := report.New(viper.GetString("format"), report.Options{Plain: viper.GetBool("plain")})
	if err != nil {
		return err
	}

	rules, err := config.Resolve(viper.Get("extends"), viper.GetStringMap("rules"))
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		log.Warn(`No rules configured; add "extends": "recommended" or a "rules" section to weblinter.json.`)
	}

	s, err := site.Load(root)
	if err != nil {
		return fmt.Errorf("load %s: %w", root, err)
	}

	res, err := lint.Run(cmd.Context(), s, rules)
	if err != nil {
		return err
	}

	warnings := res.WarningCount()
	if viper.GetBool("quiet") {
		res.Diagnostics = onlyErrors(res.Diagnostics)
	}
	if err := formatter.Format(cmd.OutOrStdout(), res); err != nil {
		return err
	}

	maxWarnings := viper.GetInt("max-warnings")
	if maxWarnings >= 0 && warnings > maxWarnings {
		log.Errorf("Too many warnings: %d (maximum allowed is %d).", warnings, maxWarnings)
		return errProblemsFound
	}
	if res.ErrorCount() > 0 {
		return errProblemsFound
	}
	return nil
}

func onlyErrors(ds []lint.Diagnostic) []lint.Diagnostic {
	var out []lint.Diagnostic
	for _, d := range ds {
		if d.Severity == lint.SeverityError {
			out = append(out, d)
		}
	}
	return out
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	switch {
	case err == nil:
		os.Exit(exitOK)
	case errors.Is(err, errProblemsFound):
		os.Exit(exitProblems)
	default:
		log.Error(err)
		os.Exit(exitUsage)
	}
}

// init function is called before main and is used to initialize the command-line interface.
func init() {
	ui.ConfigureLogger(ui.NewTheme(false))

	pf := rootCmd.PersistentFlags()
	pf.StringP("config", "c", "", "path to config file (default: ./weblinter.json)")
	pf.BoolP("verbose", "v", false, "verbose (debug) logging")
	pf.Bool("plain", false, "plain output: no colors or symbols (colors are also off when not writing to a terminal, or when NO_COLOR is set)")

	f := rootCmd.Flags()
	f.StringP("format", "f", "stylish", "output format: "+strings.Join(report.Names, ", "))
	f.Int("max-warnings", -1, "fail if there are more than this many warnings (-1: no limit)")
	f.BoolP("quiet", "q", false, "report errors only (warnings still count toward --max-warnings)")
}

// initializeConfig reads in config file.
func initializeConfig(cmd *cobra.Command) error {
	if plain, _ := cmd.Flags().GetBool("plain"); plain {
		ui.ConfigureLogger(ui.NewTheme(true))
	}
	if v, _ := cmd.Flags().GetBool("verbose"); v {
		log.SetLevel(log.DebugLevel)
	}

	if path, _ := cmd.Flags().GetString("config"); path != "" {
		viper.SetConfigFile(path)
	} else {
		viper.SetConfigName("weblinter")
		viper.SetConfigType("json")
		viper.AddConfigPath(".")
	}

	// Read the configuration file
	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return fmt.Errorf("read config: %w", err)
		}
		log.Debug("No weblinter.json found; using defaults.")
	}

	// Bind Cobra flags to Viper
	if err := viper.BindPFlags(cmd.Flags()); err != nil {
		return fmt.Errorf("bind flags: %w", err)
	}
	if viper.GetBool("plain") { // may also be set in weblinter.json
		ui.ConfigureLogger(ui.NewTheme(true))
	}

	if b, err := json.MarshalIndent(viper.AllSettings(), "", "  "); err == nil {
		log.Debug("Resolved configuration", "file", viper.ConfigFileUsed(), "settings", string(b))
	}
	return nil
}
