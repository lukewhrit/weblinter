# performance/dom-size

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages should not have an excessive DOM size.

- **Category:** performance
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)
- **Lighthouse audit:** `dom-size`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/performance/dom_size.go. -->

## Options

maxElements (number, default 1400), maxDepth (number, default 32), maxChildren (number, default 60).

```json
{
  "rules": {
    "performance/dom-size": "warn"
  }
}
```

## Examples

Incorrect:

```html
<!-- TODO -->
```

Correct:

```html
<!-- TODO -->
```

## Known limitations

Elements added by JavaScript are not counted.

## When not to use it

<!-- TODO -->
