# seo/broken-internal-links

Internal links must point to existing pages.

- **Category:** seo
- **Recommended:** `error`
- **Scope:** site (runs once per build)

## Rule details

A link to a page that doesn't exist sends visitors to a 404, and search engines
treat many broken links as a sign of a poorly maintained site. This rule checks
every `<a href>` and `<area href>` that stays on your site.

Each link is resolved the way a browser resolves it, relative to the page it
appears on (and to `<base href>`, if the page has one), and is then looked up in
the build directory. A link matches:

- the file itself (`/files/report.pdf`),
- a directory's `index.html` (`/blog/` → `blog/index.html`),
- a clean URL (`/about` → `about.html` or `about/index.html`).

Lookups are case-sensitive, like most hosting, even if your disk is not:
`/About` does not match `about.html`.

External links (`https://...`, `//cdn...`), `mailto:`, `tel:` and
`javascript:` links are not checked; weblinter never uses the network.

## Options

- `basePath` (string, default `""`): the path your site is served under, for
  example `"/docs"` for a site at `https://example.com/docs/`. Root-relative
  links outside it (`/other-app/`) are not checked.
- `checkFragments` (boolean, default `false`): also check that the
  `#fragment` of a link names an element `id` (or `<a name>`) on the target
  page. `#` and `#top` are always valid. This is off by default because some
  pages create their targets with JavaScript.

```json
{
  "rules": {
    "seo/broken-internal-links": ["error", { "basePath": "/docs", "checkFragments": true }]
  }
}
```

## Examples

With a build containing `index.html`, `about.html` and `blog/index.html`:

Incorrect:

```html
<a href="/abuot">About</a>
<a href="/blog/2023/">Old posts</a>
<a href="/About">About</a>
```

Correct:

```html
<a href="/about">About</a>
<a href="/about.html">About</a>
<a href="/blog/">Blog</a>
<a href="https://example.com/">Not checked: external</a>
```

## Known limitations

Links created by JavaScript are not seen. Redirects configured on your host
(`_redirects`, `vercel.json`) are not read yet, so a link that works only
through a redirect is reported.

## When not to use it

If parts of your site are served by another application on the same host,
set `basePath`. Don't turn the rule off.
