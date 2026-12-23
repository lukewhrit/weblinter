// Command rulesdoc regenerates the rules table in README.md from the rule
// registry, between the <!-- rules:start --> and <!-- rules:end --> markers.
//
//	go run ./tools/rulesdoc          # rewrite README.md
//	go run ./tools/rulesdoc -check   # exit 1 if README.md is out of date (CI)
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lukewhrit/weblinter/internal/lint"
	_ "github.com/lukewhrit/weblinter/internal/rules"
)

const (
	startMarker = "<!-- rules:start -->"
	endMarker   = "<!-- rules:end -->"
)

func main() {
	check := flag.Bool("check", false, "report whether the file is up to date instead of writing it")
	file := flag.String("file", "README.md", "markdown file containing the markers")
	flag.Parse()

	if err := run(*file, *check); err != nil {
		fmt.Fprintln(os.Stderr, "rulesdoc:", err)
		os.Exit(1)
	}
}

func run(file string, check bool) error {
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	before, rest, ok := bytes.Cut(src, []byte(startMarker))
	if !ok {
		return fmt.Errorf("%s: missing %s", file, startMarker)
	}
	_, after, ok := bytes.Cut(rest, []byte(endMarker))
	if !ok {
		return fmt.Errorf("%s: missing %s", file, endMarker)
	}

	var out bytes.Buffer
	out.Write(before)
	out.WriteString(startMarker + "\n")
	out.WriteString(table())
	out.WriteString(endMarker)
	out.Write(after)

	if check {
		if !bytes.Equal(src, out.Bytes()) {
			return fmt.Errorf("%s is out of date; run `make docs`", file)
		}
		return nil
	}
	return os.WriteFile(file, out.Bytes(), 0o644)
}

func table() string {
	byCat := map[lint.Category][]lint.Meta{}
	var total, done int
	for _, r := range lint.All() {
		m := r.Meta()
		byCat[m.Category] = append(byCat[m.Category], m)
		total++
		if m.Implemented {
			done++
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\n%d of %d rules implemented. Rules marked 🚧 are planned and ready for contributors.\n", done, total)
	for _, cat := range lint.Categories {
		metas := byCat[cat]
		if len(metas) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s\n\n", cat)
		b.WriteString("| Rule | Description | Recommended | Status |\n")
		b.WriteString("| --- | --- | --- | --- |\n")
		for _, m := range metas {
			status := "✅"
			if !m.Implemented {
				status = "🚧"
			}
			rec := "`" + m.DefaultSeverity.String() + "`"
			if m.DefaultSeverity == lint.SeverityOff {
				rec = ""
			}
			fmt.Fprintf(&b, "| [`%s`](docs/rules/%s.md) | %s | %s | %s |\n",
				m.ID, m.ID, escape(m.Description), rec, status)
		}
	}
	b.WriteString("\n")
	return b.String()
}

func escape(s string) string {
	return strings.NewReplacer("|", `\|`, "<", "&lt;", ">", "&gt;").Replace(s)
}
