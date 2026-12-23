# seo/meta-robots-noindex

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages should not block indexing by accident.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `is-crawlable`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/seo/meta_robots_noindex.go. -->

## Options

allow (list of strings): page path globs where noindex is expected, e.g. "404.html".

```json
{
  "rules": {
    "seo/meta-robots-noindex": "warn"
  }
}
```

## Examples

Incorrect:

```html
<!-- TODO -->
```

Correct:

```html
<!-- TODO -->
```

## When not to use it

<!-- TODO -->
