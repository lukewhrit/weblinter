# seo/canonical

Canonical links should be valid.

- **Category:** seo
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `canonical`

## Rule details

`<link rel="canonical">` tells search engines which URL is the main one for
a page. A broken canonical link is worse than none: search engines may index
the wrong URL or ignore the page.

For each page that has a canonical link, this rule reports:

- more than one canonical link (search engines may then ignore all of them),
- an `href` that is not an absolute `http://` or `https://` URL.

Across the whole build, it also reports pages whose canonical host differs
from the host most pages use. That usually means a staging, preview or old
domain leaked into the build.

## Options

- `require` (boolean, default `false`): also report pages that have no
  canonical link. Redirect pages are exempt.

```json
{
  "rules": {
    "seo/canonical": ["warn", { "require": true }]
  }
}
```

## Examples

Incorrect:

```html
<link rel="canonical" href="/pricing">
<link rel="canonical" href="https://staging.example.com/pricing">
```

Correct:

```html
<link rel="canonical" href="https://example.com/pricing">
```

## When not to use it

If your site deliberately serves pages under different hosts and points
their canonical links at each other, turn it off.
