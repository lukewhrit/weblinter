# performance/modern-image-formats

> **Status:** not implemented yet. Remove this line when the rule ships.

Large images should use WebP or AVIF.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `modern-image-formats`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/modern_image_formats.go. -->

## Options

minBytes (number, default 10240): smaller images are not reported.

```json
{
  "rules": {
    "performance/modern-image-formats": "warn"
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
