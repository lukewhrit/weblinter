# accessibility/button-name

Buttons must have an accessible name.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `button-name`

## Rule details

A button without a name is announced by screen readers as just "button",
so users can't tell what it does. Icon-only buttons (close, menu, play) are
the usual cause.

This rule checks `<button>`, elements with `role="button"`, and
`<input type="button">`. They get a name from `aria-labelledby`,
`aria-label`, their content (text, image `alt`, SVG `<title>`) or `title`. An
input's `value` also counts. `<input type="submit">` and `type="reset"` have
default names and always pass. Hidden buttons are skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/button-name": "error"
  }
}
```

## Examples

Incorrect:

```html
<button><svg><path d="..."/></svg></button>
<button><span aria-hidden="true">×</span></button>
<input type="button">
```

Correct:

```html
<button aria-label="Close"><svg><path d="..."/></svg></button>
<button>Close <span aria-hidden="true">×</span></button>
<input type="button" value="Go">
```

## Known limitations

CSS is not applied, so text hidden by a stylesheet still counts as a name.

## When not to use it

There is no good reason to turn this rule off.
