# best-practices/doctype

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages must start with <!DOCTYPE html>.

- **Category:** best-practices
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `doctype`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/bestpractices/doctype.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/doctype": "error"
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
