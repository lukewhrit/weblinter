# performance/image-dimensions

Images should have explicit width and height.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `unsized-images`

## Rule details

Until an image loads, the browser doesn't know how big it is, so it reserves
no space. When the image arrives, the content below jumps down. This layout
shift is measured as Cumulative Layout Shift (CLS), one of the Core Web
Vitals, and it makes people click the wrong thing.

With `width` and `height` attributes, the browser can reserve the right
amount of space up front. Modern browsers derive the aspect ratio from them,
so responsive images styled with `width: 100%; height: auto` still scale
correctly.

This rule reports `<img>` elements that lack a width or height, set either as
an attribute or in an inline `style`. An inline `aspect-ratio` also counts.
Values of `auto` don't reserve space and don't count. Hidden images are
skipped.

## Options

This rule has no options.

```json
{
  "rules": {
    "performance/image-dimensions": "warn"
  }
}
```

## Examples

Incorrect:

```html
<img src="hero.jpg" alt="Our office">
<img src="hero.jpg" alt="Our office" style="max-width: 100%; height: auto">
```

Correct:

```html
<img src="hero.jpg" alt="Our office" width="1600" height="900">
<img src="hero.jpg" alt="Our office" style="width: 100%; aspect-ratio: 16 / 9">
```

## Known limitations

Sizes set in external stylesheets are not seen, so images sized only by
CSS classes are reported. Add the attributes anyway: they work even before
the stylesheet loads.

## When not to use it

If every image is sized by your stylesheets, turn it off or set it to
`"warn"`.
