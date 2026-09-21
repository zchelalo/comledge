# Frontend conventions

- React SPA with Vite; no server components.
- Use the `@/` alias for imports from `src`.
- Use CSS Modules when visual components are introduced.
- Do not create barrels or deeply nested relative imports.
- UI text must go through i18next.
- Keep pages and components small; extract hooks as they grow.

## Structure and design system

- Shared visual components follow atomic design under
  `src/components/{atoms,molecules,organisms,templates}`. A component owns a
  directory with `index.tsx` and a colocated CSS Module; do not create barrels.
- Neuraclinic Web is the canonical reference for component APIs and structure.
  Port and adapt its components instead of introducing parallel primitives.
  Only port components required by an implemented feature. Its palette is not a
  visual reference for Comledge.
- Read root `PRODUCT.md` and `DESIGN.md` before frontend design work. Use the
  project-local Impeccable and Taste skills documented in
  [`design-skills.md`](design-skills.md) for new or redesigned surfaces.
- Visual values come from `src/app/tokens.css` and `src/app/typography.css`.
  Use the `--color-*`, `--font-*`, `--spacing-*`, `--shadow-*`,
  `--transition-*`, and `--z-index-*` token families.
- CSS Module class names use camelCase: `root` for the base, `variantXxx` and
  `appearanceXxx` for alternatives, `isXxx` for state, and concise semantic
  names for internal elements.

## Modules and dependencies

- Product code lives in `src/modules/<module>` and follows the backend-owned
  modules: `auth`, `user`, `article`, and `audit`.
- Add `domain`, `adapters`, `application`, and `presentation` layers only when
  they contain behavior. Do not create empty layers for ceremony.
- Module presentation components remain inside their module. Shared atomic
  components must not contain product policy.
- `src/shared` contains technical infrastructure such as HTTP, query, config,
  and notifications. It must not contain product entities or policy.
- A module domain must not import another product module. Cross-module
  composition belongs in app routes and templates.
- UI authorization is only a usability aid. The API remains the authorization
  boundary and must validate every operation.

## Visual direction

- Use one family of warm monochrome neutrals and one restrained deep-rose
  accent. Primary calls to action use ink; accent color is reserved for focus,
  selection, active navigation, and small brand details.
- Avoid blue/teal clinical colors, purple-blue gradients, nested cards, generic
  shadows, and decorative motion without an interaction or hierarchy purpose.
- Motion uses opacity and transforms, and must respect
  `prefers-reduced-motion`.
- The desktop dashboard shell uses `100dvh`: the main content owns scrolling;
  the sidebar is independent of content height and keeps its utility actions at
  the viewport bottom. Mobile may return to document scrolling.
- Sidebar navigation uses dense item spacing and reserves larger gaps only
  between groups. Collapsed rails use symmetric padding and `gap: 0` when their
  labels are visually hidden so icons remain centered. Overlay controls must not
  reserve a layout gutter.
- A sidebar collapse transition may use an `isAnimating` state, cleared from the
  sidebar `width` transition end event. Keep labels mounted and animate their
  `max-width`, `max-height`, and `opacity` with the same `--transition-base` as
  the rail width.
- For sidebar overflow, set both axes explicitly: use `overflow-x: hidden` for
  the stable navigation state and `overflow: hidden` during width animation.
  Setting only `overflow-y: hidden` can make the other axis compute to `auto` and
  flash a scrollbar. Do not set clipping overflow on the aside itself when its
  collapse control intentionally extends beyond the rail edge. Restore scrolling
  for reduced-motion users.
