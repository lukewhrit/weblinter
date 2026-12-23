# performance/image-dimensions

> **Status:** not implemented yet. Remove this line when the rule ships.

Images should have explicit width and height.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `unsized-images`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/image_dimensions.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "performance/image-dimensions": "warn"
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

## Known limitations

Sizes set in external stylesheets are not seen, so images sized purely by CSS are reported.

## When not to use it

<!-- TODO -->
