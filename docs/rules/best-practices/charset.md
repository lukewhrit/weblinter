# best-practices/charset

Pages must declare their character encoding early.

- **Category:** best-practices
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `charset`

## Rule details

If a browser doesn't know a page's encoding, it guesses, and non-ASCII text
may come out garbled ("cafÃ©"). Browsers look for the declaration only in the
first 1024 bytes of the file. A declaration found later can make the browser
re-parse the whole page.

This rule reports pages that:

- have no `<meta charset>` (or `<meta http-equiv="Content-Type">` with a
  charset),
- declare it outside `<head>`,
- declare it after the first 1024 bytes,
- declare an encoding other than UTF-8, which the HTML standard requires.

A UTF-8 byte order mark at the start of the file also declares the encoding,
and such pages pass.

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/charset": "error"
  }
}
```

## Examples

Incorrect:

```html
<head>
  <title>Café</title>
  <!-- ...1 KB of inline styles... -->
  <meta charset="utf-8">
</head>
```

Correct:

```html
<head>
  <meta charset="utf-8">
  <title>Café</title>
</head>
```

## Known limitations

A charset in the server's `Content-Type` header also works in browsers, but
weblinter can't see server headers. Declare it in the HTML as well.

## When not to use it

There is no good reason to turn this rule off.
