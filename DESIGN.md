# Comledge visual direction

## Design read

Comledge is an editorial knowledge workspace for professional teams. Its visual
language is monochrome, quiet, precise, and typographically expressive. It must
not look clinical, promotional, or like a generic gradient SaaS template.

## Palette

- Canvas: `#f7f7f5`
- Surface: `#ffffff`
- Ink: `#1a1917`
- Muted ink: `#6f6b66`
- Border: `#e7e5e1`
- Accent: deep rose `#be185d`
- Accent strong: `#9d174d`

Dark mode uses warm charcoal neutrals and a lighter rose accent. Rose is the
only decorative accent and is reserved for focus, selection, active navigation,
and small brand details. Primary calls to action use ink rather than rose.

## Typography

- Display: an editorial serif stack for large, sparse headings.
- Interface and body: IBM Plex Sans when available, then a restrained sans-serif
  fallback.
- Large headings use tight tracking and balanced wrapping. Body copy stays near
  65 characters per line.

## Layout and surfaces

- Prefer whitespace, hairline borders, and alignment over elevated cards.
- Authentication uses an asymmetric split layout on desktop and puts the form
  first on mobile.
- The product shell keeps a collapsible sidebar, but active state is a narrow
  rose rule rather than a tinted block. On desktop the shell occupies `100dvh`
  and only the content column scrolls; sidebar utilities remain anchored to the
  viewport bottom.
- Sidebar groups stay dense internally. Extra breathing room belongs between
  groups, not between individual navigation items. The collapsed rail centers
  its icons, and its collapse control overlays the canvas without changing the
  content alignment.
- The collapse control remains fully visible outside the rail edge; the rail
  must not use clipping overflow that cuts the control.
- Neuraclinic remains the structural reference for component APIs and atomic
  organization, not for color or visual identity.

## Motion

- One orchestrated entrance per surface, plus direct hover/press feedback.
- Animate only opacity and transform with restrained easing.
- Sidebar width and label reveal use the same `--transition-base` timing. Labels
  remain mounted and reveal through `max-width`, `max-height`, and `opacity`
  rather than mounting or unmounting during collapse.
- While the sidebar width is transitioning, navigation overflow is clipped so
  transient layout changes never flash a scrollbar. Reduced-motion users get an
  immediate, scrollable state.
- No bounce, elastic motion, perpetual decoration, or large parallax.
- All nonessential motion stops under `prefers-reduced-motion: reduce`.

## Quality floor

Keyboard focus, contrast, responsive behavior, i18n, touch targets, loading and
error states, and product functionality are never optional or traded for style.
