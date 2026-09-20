---
name: redesign-existing-projects
description: Use when improving an existing website or app. Audit typography, palette, layout, interaction states, accessibility, and generic UI patterns, then apply focused upgrades without breaking functionality.
license: MIT
compatibility: opencode
metadata:
  source: https://github.com/Leonxlnx/taste-skill
  scope: project
---

# Redesign Existing Projects

1. **Scan** the framework, styling method, tokens, components, responsive rules,
   and functional invariants.
2. **Diagnose** generic patterns and missing states before editing.
3. **Fix** the highest-impact issues first: typography, palette, interaction,
   layout, component polish, then edge states.
4. **Validate** functionality after every focused change.

## Audit checklist

- Typography has character, clear hierarchy, controlled line length, and
  appropriate tracking.
- Neutrals belong to one hue family; there is no more than one accent.
- Surfaces do not rely on generic card + border + shadow combinations.
- Layout has intentional whitespace and remains usable at mobile widths.
- Buttons and fields have hover, press, focus, disabled, error, and pending
  feedback.
- Motion explains entry or state change, uses transform/opacity, and stops for
  reduced-motion users.
- Existing routes, forms, API calls, validation, authorization assumptions,
  and i18n remain unchanged unless explicitly requested.

For this repository, `DESIGN.md` is the visual contract and Neuraclinic is a
structural component reference, not a palette reference.
