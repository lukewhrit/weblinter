# seo/robots-txt

> **Status:** not implemented yet. Remove this line when the rule ships.

robots.txt should be valid.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `robots-txt`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/seo/robots_txt.go. -->

## Options

require (boolean, default false): report a missing robots.txt.

```json
{
  "rules": {
    "seo/robots-txt": "warn"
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
