# seo/document-title

Pages must have a non-empty `<title>`.

- **Category:** seo
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `document-title`

## Rule details

The title is the headline of your page in search results, the label of the
browser tab, and the first thing a screen reader announces. This rule reports
pages with no `<title>`, an empty one, or more than one (browsers and search
engines use only the first).

`<title>` elements inside inline SVG are image titles, not page titles, and
are ignored.

## Options

This rule has no options.

```json
{
  "rules": {
    "seo/document-title": "error"
  }
}
```

## Examples

Incorrect:

```html
<head>
  <title></title>
</head>
```

Correct:

```html
<head>
  <title>Pricing | Example</title>
</head>
```

## When not to use it

There is no good reason to turn this rule off.
