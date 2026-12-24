# weblinter

[![CI](https://github.com/lukewhrit/weblinter/actions/workflows/ci.yml/badge.svg)](https://github.com/lukewhrit/weblinter/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-GPL-blue.svg)](LICENSE)

**weblinter** is an ESLint-style command-line tool that checks a website for performance, accessibility, SEO, best-practice and code-quality problems: Lighthouse-style audits that run as part of your CI.

It analyzes your site's **build output**: the HTML, CSS, JavaScript and images your static site generator or bundler writes to disk. It does not start a server, launch a browser or make network requests, so runs are fast, work offline and give the same result every time.

> **Status:** early development. The rule framework, CLI and CI integration work; most rules are planned but not implemented yet (see [Rules](#rules)). Contributions are very welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).

## Features

- Rules in five categories: performance, accessibility, SEO, best practices and code quality
- ESLint-style configuration: presets, per-rule severities and options
- CI-friendly: meaningful exit codes, `--max-warnings`, JSON output and GitHub Actions annotations
- A single static binary with no runtime dependencies

## Installation

With Go 1.27 or later:

```bash
go install github.com/lukewhrit/weblinter@latest
```

Prebuilt binaries for Linux, macOS and Windows are attached to each [release](https://github.com/lukewhrit/weblinter/releases).

## Usage

Build your site, then point weblinter at the output directory:

```bash
weblinter ./dist
```

Or set `"root"` in `weblinter.json` and run `weblinter` with no arguments.

| Flag | Description |
| --- | --- |
| `-c, --config <path>` | Config file to use (default `./weblinter.json`) |
| `-f, --format <name>` | Output format: `stylish` (default), `json` or `github` |
| `--max-warnings <n>` | Fail if there are more than `n` warnings (default: no limit) |
| `-q, --quiet` | Report errors only |
| `-v, --verbose` | Debug logging |
| `--plain` | No colors or symbols. Colors are already off when output is not a terminal or `NO_COLOR` is set |

`weblinter rules` lists every rule with its category, recommended severity and status.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No errors (and no more warnings than `--max-warnings`) |
| `1` | One or more errors, or too many warnings |
| `2` | Invalid flags or configuration, or the build directory could not be read |

## Configuration

Create a `weblinter.json` in your project root:

```json
{
  "root": "dist",
  "extends": "recommended",
  "rules": {
    "performance/page-weight": ["error", { "maxBytes": 500000 }],
    "seo/meta-description": "off"
  }
}
```

- `root`: the build directory to lint (a command-line argument overrides it).
- `extends`: a preset to start from. `recommended` enables every implemented rule at its recommended severity.
- `rules`: per-rule settings, applied on top of the preset. A value is a severity, or `[severity, { ...options }]` for rules that take options.

Severities:

- `"off"` (or `0`): do not run the rule
- `"warn"` (or `1`): report a warning; does not fail the run unless `--max-warnings` is exceeded
- `"error"` (or `2`): report an error and fail the run

## Using weblinter in CI

GitHub Actions, with problems shown as annotations on the pull request:

```yaml
name: weblinter
on: [push, pull_request]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - run: npm ci && npm run build   # build your site
      - uses: actions/setup-go@v6
        with:
          go-version: stable
      - run: go install github.com/lukewhrit/weblinter@latest
      - run: weblinter dist --format github --max-warnings 0
```

Any other CI system works the same way: build the site, run `weblinter`, and let the exit code pass or fail the job. Use `--format json` to process results with other tools.

## What weblinter can and cannot check

Lighthouse loads your page in a real browser. weblinter reads the files instead, which covers most audits:

- **Accessibility and SEO:** almost everything that can be seen in the HTML (alternative text, labels, ARIA validity, titles, descriptions, canonical links, robots.txt, broken links).
- **Performance:** the diagnostics behind a slow page (page weight, render-blocking resources, unoptimized images, unminified or unused code), but **not** measured timings such as LCP, CLS or TBT, or a performance score.
- **Best practices:** document structure, mixed content, vulnerable libraries and hosting header configuration, but not runtime console errors.

Content rendered only by client-side JavaScript is not seen. Checks that need a real browser are on the [roadmap](#roadmap).

## Rules

<!-- rules:start -->

16 of 37 rules implemented. Rules marked 🚧 are planned and ready for contributors.

### performance

| Rule | Description | Recommended | Status |
| --- | --- | --- | --- |
| [`performance/dom-size`](docs/rules/performance/dom-size.md) | Pages should not have an excessive DOM size | `warn` | 🚧 |
| [`performance/font-display`](docs/rules/performance/font-display.md) | Web fonts should set font-display | `warn` | 🚧 |
| [`performance/image-dimensions`](docs/rules/performance/image-dimensions.md) | Images should have explicit width and height | `warn` | ✅ |
| [`performance/modern-image-formats`](docs/rules/performance/modern-image-formats.md) | Large images should use WebP or AVIF | `warn` | 🚧 |
| [`performance/page-weight`](docs/rules/performance/page-weight.md) | Page and its assets should stay under a byte budget | `warn` | ✅ |
| [`performance/render-blocking-resources`](docs/rules/performance/render-blocking-resources.md) | Scripts and stylesheets in &lt;head&gt; should not block first paint | `warn` | 🚧 |
| [`performance/unminified-css`](docs/rules/performance/unminified-css.md) | CSS should be minified | `warn` | 🚧 |
| [`performance/unminified-javascript`](docs/rules/performance/unminified-javascript.md) | JavaScript should be minified | `warn` | 🚧 |
| [`performance/unused-css`](docs/rules/performance/unused-css.md) | Stylesheets should not ship rules that match no elements | `warn` | 🚧 |

### accessibility

| Rule | Description | Recommended | Status |
| --- | --- | --- | --- |
| [`accessibility/aria-valid-attr`](docs/rules/accessibility/aria-valid-attr.md) | ARIA attributes must be valid | `error` | 🚧 |
| [`accessibility/aria-valid-role`](docs/rules/accessibility/aria-valid-role.md) | ARIA roles must be valid | `error` | 🚧 |
| [`accessibility/button-name`](docs/rules/accessibility/button-name.md) | Buttons must have an accessible name | `error` | ✅ |
| [`accessibility/duplicate-id`](docs/rules/accessibility/duplicate-id.md) | id attributes must be unique on a page | `error` | ✅ |
| [`accessibility/form-label`](docs/rules/accessibility/form-label.md) | Form controls must have labels | `error` | ✅ |
| [`accessibility/heading-order`](docs/rules/accessibility/heading-order.md) | Heading levels should only increase by one | `warn` | 🚧 |
| [`accessibility/html-lang`](docs/rules/accessibility/html-lang.md) | The &lt;html&gt; element must have a valid lang attribute | `error` | ✅ |
| [`accessibility/image-alt`](docs/rules/accessibility/image-alt.md) | Images must have alternative text | `error` | ✅ |
| [`accessibility/link-name`](docs/rules/accessibility/link-name.md) | Links must have an accessible name | `error` | ✅ |
| [`accessibility/list-structure`](docs/rules/accessibility/list-structure.md) | Lists must be structured correctly | `error` | 🚧 |
| [`accessibility/meta-viewport`](docs/rules/accessibility/meta-viewport.md) | The viewport must not disable zooming | `error` | 🚧 |

### seo

| Rule | Description | Recommended | Status |
| --- | --- | --- | --- |
| [`seo/broken-internal-links`](docs/rules/seo/broken-internal-links.md) | Internal links must point to existing pages | `error` | ✅ |
| [`seo/canonical`](docs/rules/seo/canonical.md) | Canonical links should be valid | `warn` | ✅ |
| [`seo/crawlable-links`](docs/rules/seo/crawlable-links.md) | Links should be crawlable | `warn` | 🚧 |
| [`seo/document-title`](docs/rules/seo/document-title.md) | Pages must have a non-empty &lt;title&gt; | `error` | ✅ |
| [`seo/duplicate-titles`](docs/rules/seo/duplicate-titles.md) | Pages should have unique titles | `warn` | ✅ |
| [`seo/hreflang`](docs/rules/seo/hreflang.md) | hreflang links should be valid | `warn` | 🚧 |
| [`seo/link-text`](docs/rules/seo/link-text.md) | Links should have descriptive text | `warn` | 🚧 |
| [`seo/meta-description`](docs/rules/seo/meta-description.md) | Pages should have a meta description | `warn` | ✅ |
| [`seo/meta-robots-noindex`](docs/rules/seo/meta-robots-noindex.md) | Pages should not block indexing by accident | `warn` | 🚧 |
| [`seo/robots-txt`](docs/rules/seo/robots-txt.md) | robots.txt should be valid | `warn` | 🚧 |

### best-practices

| Rule | Description | Recommended | Status |
| --- | --- | --- | --- |
| [`best-practices/charset`](docs/rules/best-practices/charset.md) | Pages must declare their character encoding early | `error` | ✅ |
| [`best-practices/doctype`](docs/rules/best-practices/doctype.md) | Pages must start with &lt;!DOCTYPE html&gt; | `error` | ✅ |
| [`best-practices/headers-config`](docs/rules/best-practices/headers-config.md) | Hosting config should set security and caching headers | `warn` | 🚧 |
| [`best-practices/mixed-content`](docs/rules/best-practices/mixed-content.md) | Pages should not load resources over plain HTTP | `error` | ✅ |
| [`best-practices/vulnerable-libraries`](docs/rules/best-practices/vulnerable-libraries.md) | Bundled JavaScript libraries should not have known vulnerabilities | `warn` | 🚧 |

### quality

| Rule | Description | Recommended | Status |
| --- | --- | --- | --- |
| [`quality/deprecated-elements`](docs/rules/quality/deprecated-elements.md) | Pages should not use obsolete HTML elements | `warn` | 🚧 |
| [`quality/inline-event-handlers`](docs/rules/quality/inline-event-handlers.md) | Pages should not use inline event handler attributes | `warn` | 🚧 |

<!-- rules:end -->

## Roadmap

1. **Static rules** (current): implement the planned rules above.
2. **Source positions:** line numbers for every diagnostic, for precise editor and CI annotations.
3. **More output formats:** SARIF for GitHub code scanning.
4. **Runtime audits (optional):** serve the build locally, or start your production server from a configured command, and load pages in a headless browser to measure Core Web Vitals and check the rendered page. weblinter will only ever load pages it serves or starts itself.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up the project, add or implement a rule, and submit a pull request. [docs/architecture.md](docs/architecture.md) explains how the pieces fit together.

## License

[GNU GPL v3.0](LICENSE)
