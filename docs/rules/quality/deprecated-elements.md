# quality/deprecated-elements

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages should not use obsolete HTML elements.

- **Category:** quality
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/quality/deprecated_elements.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "quality/deprecated-elements": "warn"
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
