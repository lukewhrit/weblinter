# performance/render-blocking-resources

> **Status:** not implemented yet. Remove this line when the rule ships.

Scripts and stylesheets in <head> should not block first paint.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `render-blocking-resources`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/render_blocking_resources.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "performance/render-blocking-resources": "warn"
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
