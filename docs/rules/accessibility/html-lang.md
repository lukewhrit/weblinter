# accessibility/html-lang

> **Status:** not implemented yet. Remove this line when the rule ships.

The <html> element must have a valid lang attribute.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `html-has-lang, html-lang-valid`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/accessibility/html_lang.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/html-lang": "error"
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
