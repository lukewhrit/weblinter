# performance/unused-css

> **Status:** not implemented yet. Remove this line when the rule ships.

Stylesheets should not ship rules that match no elements.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `unused-css-rules`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/unused_css.go. -->

## Options

ignore (list of strings): selectors or class-name patterns to treat as used, for classes added by JavaScript. threshold (number, default 0.5): minimum unused fraction before reporting.

```json
{
  "rules": {
    "performance/unused-css": "warn"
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

## Known limitations

Classes added only at runtime by JavaScript look unused. Rules inside @media and @supports are matched as if the condition applies.

## When not to use it

<!-- TODO -->
