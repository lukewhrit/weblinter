# performance/unminified-javascript

> **Status:** not implemented yet. Remove this line when the rule ships.

JavaScript should be minified.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `unminified-javascript`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/unminified_javascript.go. -->

## Options

minBytes (number, default 2048) and minPercent (number, default 10): both must be exceeded.

```json
{
  "rules": {
    "performance/unminified-javascript": "warn"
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
