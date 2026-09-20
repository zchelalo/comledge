---
name: impeccable
description: Use for frontend design critique, shaping, color, typography, layout, animation, accessibility audits, and final polish. Apply when creating or improving visual UI while preserving product behavior.
license: Apache-2.0
compatibility: opencode
metadata:
  source: https://github.com/pbakaus/impeccable
  scope: project
---

# Impeccable

Project-local design workflow adapted from `pbakaus/impeccable`.

## Workflow

1. Read `PRODUCT.md`, `DESIGN.md`, and the relevant product documentation.
2. Diagnose hierarchy, typography, color, spacing, interaction, accessibility,
   responsive behavior, and motion before changing code.
3. Preserve the existing framework, component APIs, and product behavior.
4. Spend visual boldness in one place; keep the rest quiet and disciplined.
5. Use design tokens rather than local color or spacing values.
6. Prefer purposeful interaction feedback over decorative ambient motion.
7. Respect `prefers-reduced-motion`, keyboard focus, contrast, and touch size.
8. Validate in a browser at desktop and mobile widths whenever possible.

## Useful modes

- **shape**: define the visual direction and hierarchy before implementation.
- **critique**: explain why the current UI feels generic or unclear.
- **colorize**: introduce one intentional accent into a neutral system.
- **typeset**: establish deliberate font roles, scale, tracking, and line length.
- **layout**: improve alignment, whitespace, density, and responsive behavior.
- **animate**: add one orchestrated entrance and interaction feedback.
- **audit**: check accessibility, responsive behavior, and performance.
- **polish**: remove inconsistencies and unnecessary decoration before shipping.

## Guardrails

- Avoid generic purple-blue gradients, nested cards, arbitrary shadows, and
  identical radii everywhere.
- Avoid default system typography unless `DESIGN.md` explicitly chooses it.
- Never trade clarity, accessibility, or product behavior for visual novelty.
- The user's brief and repository design contract override upstream defaults.

Upstream installation/update information is documented in
`docs/guidelines/design-skills.md`.
