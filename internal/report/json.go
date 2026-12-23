package report

import (
	"encoding/json"
	"io"

	"github.com/lukewhrit/weblinter/internal/lint"
)

// JSON writes the result as a single JSON object, for tooling and CI.
type JSON struct{}

type jsonResult struct {
	lint.Result
	ErrorCount   int               `json:"errorCount"`
	WarningCount int               `json:"warningCount"`
	RuleErrors   map[string]string `json:"ruleErrors,omitempty"`
}

func (JSON) Format(w io.Writer, res lint.Result) error {
	out := jsonResult{
		Result:       res,
		ErrorCount:   res.ErrorCount(),
		WarningCount: res.WarningCount(),
	}
	if out.Diagnostics == nil {
		out.Diagnostics = []lint.Diagnostic{}
	}
	if len(res.RuleErrors) > 0 {
		out.RuleErrors = map[string]string{}
		for id, err := range res.RuleErrors {
			out.RuleErrors[id] = err.Error()
		}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
