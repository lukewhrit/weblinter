# accessibility/link-name

Links must have an accessible name.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `link-name`

## Rule details

A link without a name is announced by screen readers as just "link", so
users can't tell where it goes. This usually happens with icon links: an SVG
or icon-font glyph with no text.

An `<a href>` gets its name from, in order: `aria-labelledby`, `aria-label`,
its text content, the `alt` text of an image inside it, an SVG `<title>`
inside it, or its `title` attribute. Content hidden with `aria-hidden="true"`
doesn't count. Links that are themselves hidden are skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/link-name": "error"
  }
}
```

## Examples

Incorrect:

```html
<a href="https://github.com/example"><svg><path d="..."/></svg></a>
<a href="/"><img src="logo.png" alt=""></a>
<a href="/next"><span aria-hidden="true">→</span></a>
```

Correct:

```html
<a href="https://github.com/example" aria-label="GitHub"><svg><path d="..."/></svg></a>
<a href="/"><img src="logo.png" alt="Home"></a>
<a href="/next">Next page <span aria-hidden="true">→</span></a>
```

## Known limitations

CSS is not applied, so text hidden by a stylesheet (for example with
`display: none`) still counts as a name.

## When not to use it

There is no good reason to turn this rule off.
