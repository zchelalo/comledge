# Frontend design skills

Comledge keeps its design guidance project-local so every contributor and agent
uses the same product and visual context.

## Installed skills

| Skill | Source | Use |
|---|---|---|
| `impeccable` | [pbakaus/impeccable](https://github.com/pbakaus/impeccable) | Shape, critique, color, type, layout, animation, audit, and polish |
| `design-taste-frontend` | [Leonxlnx/taste-skill](https://github.com/Leonxlnx/taste-skill) | Distinctive visual direction and anti-template checks |
| `redesign-existing-projects` | [Leonxlnx/taste-skill](https://github.com/Leonxlnx/taste-skill) | Audit-first improvements to existing UI without functional rewrites |

The copies under `.opencode/skills` are intentionally concise project-local
adapters. The upstream repositories remain the canonical source for their full
workflows and licenses.

## Usage

Read `PRODUCT.md` and `DESIGN.md` before using a design skill. Product behavior,
accessibility, existing component APIs, and an explicit user brief override any
skill default.

- New or substantially reshaped surface: use `impeccable` and
  `design-taste-frontend`.
- Existing UI polish: additionally use `redesign-existing-projects`.
- Prefer focused CSS and component changes. Do not migrate frameworks or add an
  animation library solely for polish.
- Always validate desktop, mobile, keyboard navigation, and reduced motion.

OpenCode discovers these files after restart.

## Refreshing upstream guidance

When Node.js is available, the upstream recommended commands are:

```bash
npx impeccable install --providers=opencode --scope=project
npx skills add https://github.com/Leonxlnx/taste-skill --skill design-taste-frontend --skill redesign-existing-projects
```

Review generated files before replacing the project adaptations. Record the
upstream revision and reapply the Comledge-specific constraints from
`DESIGN.md`.
