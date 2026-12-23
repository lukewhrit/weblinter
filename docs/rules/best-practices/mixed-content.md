# best-practices/mixed-content

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages should not load resources over plain HTTP.

- **Category:** best-practices
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `is-on-https`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/bestpractices/mixed_content.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/mixed-content": "error"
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
