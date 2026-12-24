# seo/duplicate-titles

Pages should have unique titles.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** site (runs once per build)

## Rule details

When several pages share a title, they look identical in search results and
browser tabs, and search engines may treat them as duplicates. This often
happens when a layout sets one fixed title, or when paginated lists
(`/blog/page/2/`) reuse the first page's title.

The rule groups pages by title (whitespace is collapsed before comparing) and
reports every page in a group of two or more, naming the others. Pages with
no title are left to [`seo/document-title`](document-title.md). Redirect
pages and pages marked `noindex` are skipped, since they never appear in
search results.

## Options

This rule has no options.

```json
{
  "rules": {
    "seo/duplicate-titles": "warn"
  }
}
```

## Examples

Incorrect (in `blog/index.html` and `blog/page/2/index.html`):

```html
<title>Blog | Example</title>
```

Correct:

```html
<title>Blog | Example</title>
<title>Blog, page 2 | Example</title>
```

## When not to use it

If your site isn't meant to be found through search engines, turn it off.
