# accessibility/form-label

Form controls must have labels.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `label`

## Rule details

Without a label, screen reader users don't know what a field is for. A
visible label also gives everyone a bigger click target. Placeholder text is
not a label: it disappears as soon as someone starts typing, and many screen
readers don't announce it.

This rule checks `<input>` (except types `hidden`, `submit`, `reset`, `button`
and `image`), `<select>` and `<textarea>`. A control is labelled by any of:

- a `<label for="...">` matching its `id`,
- a `<label>` wrapped around it,
- `aria-label`, `aria-labelledby` pointing at text, or `title`.

Hidden controls are skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/form-label": "error"
  }
}
```

## Examples

Incorrect:

```html
<input type="email" placeholder="Email">
<select name="size"><option>S</option></select>
```

Correct:

```html
<label for="email">Email</label>
<input id="email" type="email">

<label>Size <select name="size"><option>S</option></select></label>

<input type="search" aria-label="Search the docs">
```

## When not to use it

There is no good reason to turn this rule off. If a visible label doesn't fit
the design, use `aria-label`.
