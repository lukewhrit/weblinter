# performance/page-weight

Page and its assets should stay under a byte budget.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `total-byte-weight`

## Rule details

Every byte a page needs has to be downloaded before it is fully usable, which
hurts most on slow or metered connections. This rule adds up the size of each
HTML file and the local stylesheets, scripts and images it references, and
reports pages whose total exceeds the budget.

Each asset is counted once per page, even if it is referenced more than once.
Assets loaded from other origins (`https://cdn.example.com/...`) cannot be
measured offline; they are not counted and the message says how many were
skipped.

## Options

- `maxBytes` (number, default `1048576`, i.e. 1 MiB): the budget in bytes.

```json
{
  "rules": {
    "performance/page-weight": ["error", { "maxBytes": 500000 }]
  }
}
```

## Examples

With `"maxBytes": 500000`:

Incorrect (a 300 KB page that loads a 400 KB image):

```html
<!doctype html>
<img src="/img/hero.png" alt="Hero image">
```

Correct (the same image as a 90 KB WebP):

```html
<!doctype html>
<img src="/img/hero.webp" alt="Hero image">
```

## Known limitations

Sizes are uncompressed bytes on disk; what goes over the wire is usually
smaller because of gzip or brotli. Fonts, CSS `url()` references, `srcset`
candidates and resources loaded by JavaScript are not counted yet.

## When not to use it

If your pages are intentionally heavy (an image gallery, a web app shell),
raise `maxBytes` rather than turning the rule off.
