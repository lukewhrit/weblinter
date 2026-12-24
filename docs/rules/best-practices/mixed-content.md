# best-practices/mixed-content

Pages should not load resources over plain HTTP.

- **Category:** best-practices
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `is-on-https`

## Rule details

On a page served over HTTPS, browsers block scripts, stylesheets, iframes
and other active content loaded over plain `http://`, and they upgrade or
flag images and media. The page breaks or shows a "not secure" warning, and
anything loaded over HTTP can be read or changed on the network.

This rule reports `http://` URLs in:

- `<script src>`, and `<link href>` for stylesheets, icons, preloads,
  prefetches and manifests,
- `<img src>` and `srcset`, `<source src>` and `srcset`,
- `<iframe>`, `<audio>`, `<video>` (including `poster`), `<track>`,
  `<object>` and `<embed>`,
- `<form action>`, since submitting the form would send its data unencrypted.

Ordinary links (`<a href="http://...">`), canonical and alternate links are
navigation, not loaded resources, and are fine.

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/mixed-content": "error"
  }
}
```

## Examples

Incorrect:

```html
<script src="http://cdn.example.com/lib.js"></script>
<img src="photo.jpg" srcset="http://cdn.example.com/photo@2x.jpg 2x">
```

Correct:

```html
<script src="https://cdn.example.com/lib.js"></script>
<img src="photo.jpg" srcset="/photo@2x.jpg 2x">
```

## When not to use it

If the site is only ever served over plain HTTP (an intranet tool, for
example), turn it off.
