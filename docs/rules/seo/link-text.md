# seo/link-text

> **Status:** not implemented yet. Remove this line when the rule ships.

Links should have descriptive text.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `link-text`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/seo/link_text.go. -->

## Options

extra (list of strings): additional phrases to flag.

```json
{
  "rules": {
    "seo/link-text": "warn"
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
