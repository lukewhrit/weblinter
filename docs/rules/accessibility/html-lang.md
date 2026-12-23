# accessibility/html-lang

The `<html>` element must have a valid lang attribute.

- **Category:** accessibility
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `html-has-lang, html-lang-valid`

## Rule details

Screen readers use the page's language to pick a voice and pronunciation.
Without it, they fall back to the user's default language and may read
French text with English pronunciation. Browsers also use it for
translation, hyphenation and spell checking.

This rule reports a missing or empty `lang` attribute on `<html>`, and values
that are not valid [BCP 47](https://www.rfc-editor.org/info/bcp47) language
tags (`en`, `en-GB`, `pt-BR`, `zh-Hant`).

## Options

This rule has no options.

```json
{
  "rules": {
    "accessibility/html-lang": "error"
  }
}
```

## Examples

Incorrect:

```html
<html>
<html lang="">
<html lang="english">
```

Correct:

```html
<html lang="en">
<html lang="en-GB">
```

## When not to use it

There is no good reason to turn this rule off.
