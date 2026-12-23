# accessibility/image-alt

Images must have alternative text.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `image-alt`

## Rule details

Screen readers announce an image by reading its alternative text. Without
it, they read the file name ("IMG underscore 4032 dot jpeg") or nothing at
all, and the information in the image is lost.

This rule reports:

- `<img>` elements without an `alt` attribute. `alt=""` is valid and marks an
  image as decorative, so screen readers skip it. `role="presentation"` and
  `role="none"` do the same.
- Image buttons (`<input type="image">`) and image map areas (`<area href>`)
  without non-empty alternative text. They are controls, so they need a name.

A non-empty `aria-label`, `aria-labelledby` pointing at text, or `title` also
counts as alternative text. Images hidden with `aria-hidden="true"` or the
`hidden` attribute are skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/image-alt": "error"
  }
}
```

## Examples

Incorrect:

```html
<img src="chart.png">
<input type="image" src="search.png">
```

Correct:

```html
<img src="chart.png" alt="Sales doubled between March and June">
<img src="divider.svg" alt="">
<input type="image" src="search.png" alt="Search">
```

## When not to use it

There is no good reason to turn this rule off. Mark decorative images with
`alt=""` instead.
