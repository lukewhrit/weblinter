# best-practices/doctype

Pages must start with `<!DOCTYPE html>`.

- **Category:** best-practices
- **Recommended:** `error`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `doctype`

## Rule details

Without a doctype, or with an old HTML 4 or XHTML one, browsers render the
page in quirks mode or limited-quirks mode. They then emulate decades-old
bugs in layout and CSS, so your page can look different from browser to
browser.

This rule reports pages whose first node (comments aside) isn't a doctype,
and doctypes other than `<!DOCTYPE html>`. The case doesn't matter, and the
legacy form `<!DOCTYPE html SYSTEM "about:legacy-compat">` is accepted.

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/doctype": "error"
  }
}
```

## Examples

Incorrect:

```html
<html lang="en">
<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
```

Correct:

```html
<!DOCTYPE html>
<html lang="en">
```

## When not to use it

If your build output includes HTML fragments that are inserted into other
pages rather than served on their own. Per-file settings are planned; until
then, set the rule to `"warn"`.
