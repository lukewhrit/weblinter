# best-practices/vulnerable-libraries

> **Status:** not implemented yet. Remove this line when the rule ships.

Bundled JavaScript libraries should not have known vulnerabilities.

- **Category:** best-practices
- **Recommended:** `warn`
- **Scope:** site (runs once per build)
- **Lighthouse audit:** `no-vulnerable-libraries`

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/bestpractices/vulnerable_libraries.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "best-practices/vulnerable-libraries": "warn"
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

Only libraries with a recognizable banner are detected, and the vulnerability table is maintained by hand.

## When not to use it

<!-- TODO -->
