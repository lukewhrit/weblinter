# Contributing to weblinter

Thanks for your interest in weblinter! Bug reports, rule proposals, documentation fixes and code are all welcome. The easiest way to start is to pick a rule marked 🚧 in the [README](README.md#rules) and implement it.

By taking part you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Setup

You need Go (the version in `go.mod` or later) and `make`. [golangci-lint](https://golangci-lint.run/welcome/install/) v2 is optional locally; CI runs it on every pull request.

```bash
git clone https://github.com/lukewhrit/weblinter
cd weblinter
make test                              # run all tests
make build                             # build bin/weblinter
./bin/weblinter testdata/fixture-site  # lint the sample site
```

Useful targets: `make help` lists them all; `make lint` runs golangci-lint; `make docs` regenerates the rules table in the README; `make cover` writes a coverage report.

## How the code is organized

```
cmd/                 CLI (cobra): flags, config loading, exit codes
internal/site/       loads the build directory: pages, parsed HTML, referenced assets
internal/lint/       rule interfaces, registry, runner, severities, diagnostics
internal/lint/linttest/  helpers for testing a rule against an in-memory site
internal/config/     turns weblinter.json "extends"/"rules" into rule settings
internal/report/     output formats (stylish, json, github)
internal/rules/<category>/  the rules, one file per rule
docs/rules/<category>/      one documentation page per rule
tools/newrule/       scaffolds a new rule
tools/rulesdoc/      generates the README rules table
testdata/fixture-site/  a small build directory used by the end-to-end tests
```

[docs/architecture.md](docs/architecture.md) describes the data flow and design principles in more detail. The most important one: **weblinter never fetches anything over the network.** Rules read the build output through `rc.Site.FS`.

## Implementing a planned rule

Every planned rule already has three files:

- `internal/rules/<category>/<rule_name>.go`: the rule. Its doc comment says what to check, the options and the known limitations. `Check` (or `CheckSite`) returns `lint.ErrNotImplemented`.
- `internal/rules/<category>/<rule_name>_test.go`: a skipped table test with empty `valid` and `invalid` cases.
- `docs/rules/<category>/<rule-name>.md`: the documentation page, with TODOs.

To implement one:

1. Comment on (or open) an issue so others know you're working on it.
2. Write the test cases first: fill in `valid` and `invalid`, and delete the `t.Skip` line.
3. Implement `Check`/`CheckSite`. Use `performance/page_weight.go` as the reference.
4. Set `Implemented: true` in `Meta`. The rule then joins the `recommended` preset at its `DefaultSeverity`. If you think the default severity is wrong, say so in the PR.
5. Fill in the documentation page: rule details, options, examples, limitations. Delete the "Status: not implemented yet" line.
6. Run `make docs` to update the README table, then `make test lint`.

### Writing rules

- **Page or site rule.** A `PageRule` runs once per HTML file and is the default. A `SiteRule` runs once per build. Use it when the rule looks across pages (duplicate titles, broken links) or at shared files (stylesheets, `robots.txt`), so each problem is reported once rather than once per page.
- **What a rule can see.** `rc.Page.Doc` is the parsed HTML (`golang.org/x/net/html`), `rc.Page.Body` the raw bytes, and `rc.Page.Assets` the stylesheets, scripts and images the page references, resolved to files in the build. Other files can be read with `fs.ReadFile(rc.Site.FS, path)`.
- **Reporting.** Call `rc.Report(lint.Diagnostic{Message: ..., Location: ...})` once per problem. Write the message as a short statement of what is wrong ("image has no alt attribute"), and use `Location` for the asset path or a short description of the element. Site rules must set `File`, or leave it empty for site-level problems.
- **Options.** Read them with `rc.OptionNumber`, `rc.OptionBool` and `rc.OptionStrings`, which ignore key case (the config loader lowercases keys). Return an error for an invalid option value: the run then reports that the rule failed rather than silently ignoring the option. Document every option in the rule's doc comment and docs page.
- **Errors.** Return an error only when the rule cannot do its job (an invalid option, an unreadable file). Problems in the site are diagnostics, not errors.
- **Concurrency.** Rules run concurrently. Don't mutate the site, page or any package-level state; precompute lookup tables at package init.
- **Dependencies.** Prefer the standard library and `golang.org/x`. If a rule needs a third-party package (a CSS parser, selector matching), mention it in the PR so we can agree on one package for all rules.
- **False positives.** A linter that cries wolf gets turned off. When static analysis can't be sure, don't report, or offer an option, and note the limitation in the docs.

## Adding a new rule

Open a "Rule proposal" issue first, so the scope and name can be agreed before you write code. Then scaffold it:

```bash
make new-rule RULE=seo/my-rule ARGS='-description "Pages should do X"'
# or directly, with every option:
go run ./tools/newrule -description "Pages should do X" -severity warn \
  -check "What the rule flags" -options "..." -limits "..." -lighthouse audit-id \
  [-site] seo/my-rule
```

This creates the three files above and registers the category package. Then follow the steps under "Implementing a planned rule".

Rule names are lowercase kebab-case and describe what is checked, not the fix (`image-alt`, not `add-alt-text`). Prefer the Lighthouse or axe name when one exists.

## Pull requests

- Keep PRs focused: one rule or one change per PR.
- Make sure `make test lint` passes and `make docs` leaves no diff.
- Add or update tests for anything you change. Rule tests should cover the edge cases listed in the rule's doc comment.
- Write commit messages in the imperative mood ("Add seo/canonical rule"), with a body explaining *why* when it isn't obvious.
- New dependencies, changes to the `lint` interfaces and changes to output formats need a short justification in the PR description.

## Reporting bugs and security issues

Use the issue templates for bugs and feature requests. Please report security vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).
