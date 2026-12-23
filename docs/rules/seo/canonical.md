# seo/canonical

> **Status:** not implemented yet. Remove this line when the rule ships.

Canonical links should be valid.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `canonical`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/seo/canonical.go. -->

## Options

require (boolean, default false): also report pages without a canonical link.

```json
{
  "rules": {
    "seo/canonical": "warn"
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
