# best-practices/headers-config

> **Status:** not implemented yet. Remove this line when the rule ships.

Hosting config should set security and caching headers.

- **Category:** best-practices
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `csp-xss`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/bestpractices/headers_config.go. -->

## Options

require (list of strings): header names to require, replacing the default set.

```json
{
  "rules": {
    "best-practices/headers-config": "warn"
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

Headers added by a CDN, reverse proxy or server at runtime are not visible, and config files outside the build directory are not read yet.

## When not to use it

<!-- TODO -->
