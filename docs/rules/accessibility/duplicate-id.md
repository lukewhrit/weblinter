# accessibility/duplicate-id

> **Status:** not implemented yet. Remove this line when the rule ships.

id attributes must be unique on a page.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `duplicate-id-aria`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/accessibility/duplicate_id.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/duplicate-id": "error"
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
