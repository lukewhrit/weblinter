# seo/broken-internal-links

> **Status:** not implemented yet. Remove this line when the rule ships.

Internal links must point to existing pages.

- **Category:** seo
- **Recommended:** `error`
- **Scope:** site (runs once per build)

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/seo/broken_internal_links.go. -->

## Options

checkFragments (boolean, default false): also check that #fragment targets exist as an id on the target page.

```json
{
  "rules": {
    "seo/broken-internal-links": "error"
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
