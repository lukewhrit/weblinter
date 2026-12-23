# quality/inline-event-handlers

> **Status:** not implemented yet. Remove this line when the rule ships.

Pages should not use inline event handler attributes.

- **Category:** quality
- **Recommended:** `warn`
- **Scope:** page (runs on every HTML file)

## Rule details

<!-- TODO: explain, for users, what this rule flags and why it matters.
Implementation notes are in the doc comment in internal/rules/quality/inline_event_handlers.go. -->

## Options

This rule has no options.

```json
{
  "rules": {
    "quality/inline-event-handlers": "warn"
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

## When not to use it

<!-- TODO -->
