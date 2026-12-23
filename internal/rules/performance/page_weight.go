package performance

import (
	"context"
	"fmt"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(pageWeight{}) }

const defaultMaxBytes = 1 << 20 // 1 MiB

// pageWeight flags pages whose HTML plus local stylesheets, scripts and
// images exceed a byte budget.
//
// This is the reference implementation for contributors: read options with
// the rc.Option* helpers, return an error for invalid options, and call
// rc.Report once per problem.
//
// Options:
//   - maxBytes (number, default 1 MiB): the budget in bytes.
type pageWeight struct{}

func (pageWeight) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/page-weight",
		Category:        lint.CategoryPerformance,
		Description:     "Page and its assets should stay under a byte budget",
		DocsURL:         lint.DocsURL("performance/page-weight"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (pageWeight) Check(_ context.Context, rc *lint.PageContext) error {
	maxBytes, err := rc.OptionNumber("maxBytes", defaultMaxBytes)
	if err != nil {
		return err
	}
	budget := int64(maxBytes)

	// Sizes are uncompressed bytes on disk.
	// TODO: optional gzip/brotli estimate, since that is what goes over the wire.
	total := int64(len(rc.Page.Body))
	seen := map[string]bool{}
	assets, external := 0, 0
	for _, a := range rc.Page.Assets {
		switch {
		case a.External:
			external++
		case a.Path != "" && !seen[a.Path]:
			seen[a.Path] = true
			total += a.Size
			assets++
		}
	}

	if total > budget {
		msg := fmt.Sprintf("page weighs %s (document + %d local assets), budget is %s",
			humanBytes(total), assets, humanBytes(budget))
		if external > 0 {
			msg += fmt.Sprintf("; %d external assets not counted", external)
		}
		rc.Report(lint.Diagnostic{Message: msg})
	}
	return nil
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
