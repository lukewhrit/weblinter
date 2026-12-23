# seo/meta-description

Pages should have a meta description.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `meta-description`

## Rule details

Search engines often show the meta description under the title in search
results. Without one, they pick a snippet from the page that may not
represent it well. This rule reports pages with no
`<meta name="description">`, or one with empty content.

The Open Graph `og:description` is a separate tag for social previews and
does not count. Redirect pages (`<meta http-equiv="refresh">`) are skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "seo/meta-description": "warn"
  }
}
```

## Examples

Incorrect:

```html
<head>
  <title>Pricing | Example</title>
</head>
```

Correct:

```html
<head>
  <title>Pricing | Example</title>
  <meta name="description" content="Plans for teams of every size, with a free tier for open source.">
</head>
```

## When not to use it

If your site isn't meant to be found through search engines (an internal
tool, for example), turn it off.
