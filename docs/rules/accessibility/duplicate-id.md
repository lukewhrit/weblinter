# accessibility/duplicate-id

id attributes must be unique on a page.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `duplicate-id-aria`

## Rule details

An `id` must identify exactly one element. When two elements share one,
everything that refers to it by id breaks quietly: `<label for>`,
`aria-labelledby`, `aria-describedby`, in-page links (`#id`), and scripts
calling `getElementById`. Each of them picks only the first element.

This rule reports each duplicated `id` once per page, with the number of
elements that use it. The message says when a label or ARIA attribute refers
to that id, since those references are now ambiguous. Duplicates often come
from a component rendered twice, such as a search form in both the header
and the footer.

Elements inside `<template>` are not part of the page and are ignored.

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/duplicate-id": "error"
  }
}
```

## Examples

Incorrect:

```html
<label for="q">Search</label><input id="q">
<!-- later, in the footer -->
<label for="q">Search</label><input id="q">
```

Correct:

```html
<label for="header-q">Search</label><input id="header-q">
<label for="footer-q">Search</label><input id="footer-q">
```

## When not to use it

There is no good reason to turn this rule off.
