# Amarolio Portfolio — Design System

> Source of truth for the SvelteKit portfolio in `client/`. A page-specific file under
> `pages/` overrides this file.

**Product:** Developer portfolio for Muhammad Habil Amardias
**Stack detected:** SvelteKit 3, TypeScript, scoped CSS, adapter-node
**Updated:** 2026-12-19

## Direction

A quiet, editorial portfolio on a deep green-black surface. Frosted panels carry the
content, while self-hosted serif display type, technical sans-serif body type, and a small
amount of monospace labelling give it a precise, human tone.

The three explicit brief decisions that override the generated starter profile:

- **Style:** Glassmorphism was requested. The generated proposal was Minimalism & Swiss
  Style; use the Swiss clarity for layout and spacing, but the surface treatment is
  frosted glass.
- **Colour:** Calming sea-glass, sand, and mist-blue on dark. The generated palette included
  gold and purple; those are removed so the page stays cool and calm.
- **Type:** Newsreader with Manrope. The generated Inter/Inter pairing was replaced to give
  the headlines an editorial voice while keeping small UI text plain and legible.

The generated "Trust & Authority" structure is kept only where it fits a personal
portfolio: concrete proof, clear case studies, visible outcomes, and one direct contact path.

## Colour tokens

| Role | Value | Notes |
| --- | --- | --- |
| Background | `#071411` | Deep green-black; never pure black |
| Text | `#eef5ef` | 16.96:1 on background |
| Secondary text | `#a8bcb3` | 9.41:1 on background |
| Faint text | `#7e988d` | 6.05:1 on background |
| Mint accent | `#b7e3d3` | 13.37:1; primary button is dark text on this |
| Strong mint | `#86cdb6` | Hover/support accent |
| Sage | `#c2d8a6` | Research project accent |
| Sky | `#a7cbdf` | Amarfin project accent |
| Sand | `#e4c798` | Amary project accent |
| Glass fill | `rgba(212, 237, 228, 0.065–0.10)` | Layered gradient with a 1px highlight |
| Glass border | `rgba(221, 242, 234, 0.14)` | `0.25` on hover/emphasis |

No gradients that move through purple or pink. Section spacing is wide; small metadata uses
muted tones but still meets 4.5:1. Project accent colours are used for small labels and
illustrative SVG strokes, not as body-text colour on unknown backgrounds.

### Atmosphere

The page background is one fixed layer with three restrained radial washes: mint at the top
left, cool blue at the top right, and a low green glow at the bottom. A faint 84px grid is
masked to the top of the viewport. It should read as a surface, not a graphic.

## Typography

- **Display:** `Newsreader Variable`, weight 400, italic for the second hero line and
  reflections. Tight tracking (`-0.03em` to `-0.04em`), line-height 0.94–1.05.
- **Body/UI:** `Manrope Variable`, 400–700.
- **Labels/tags:** system monospace at 10–11px, uppercase with `0.1em+` tracking. Never use
  monospace for paragraphs.
- **Body sizes:** 16–17px with 1.7–1.82 line-height; small explanatory text stays at 12px or
  above.
- Both fonts are self-hosted through Fontsource. No external font requests.

## Layout

- Content width: `1180px`; gutters: `clamp(1rem, 4vw, 2.5rem)`; 12-column thinking with
  simple grid breakpoints.
- Hero: full-width text-led layout; intro and actions split into two columns on desktop and
  collapse to one column at `900px`. There is no portrait on the landing page.
- Featured work: full-width spotlight card for Amarolio, then three equal cards; the small
  card grid becomes one column at `1020px`.
- Experience: card list + sticky education card on desktop; one column at `960px`.
- Skills: two-column card grid; one column at `760px`.
- Project list: two-column card grid; one column at `780px`.
- Case study: main story column + sticky facts sidebar; one column at `960px`.
- Sections use `clamp(4.5rem, 8vw, 8.5rem)` vertical rhythm. Headers and content share one
  left edge.

## Components

### Glass surface

```css
border: 1px solid rgba(221, 242, 234, 0.14);
background: linear-gradient(145deg, rgba(212, 237, 228, 0.10), rgba(212, 237, 228, 0.065));
box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.07), 0 28px 80px -40px rgba(0, 0, 0, 0.85);
backdrop-filter: blur(22px) saturate(135%);
border-radius: 30px;
```

Use a solid dark fallback under `@supports not (backdrop-filter: blur(1px))`. Do not nest
more than one blurred surface inside another.

### Buttons and links

- Primary: mint filled pill, 48px minimum height, dark text, no underline.
- Secondary: transparent glass pill with 1px border and light text.
- Text link: 44px minimum hit height; underline or shift the arrow by 3–4px on hover.
- All controls get the global 2px mint focus-visible ring. Do not remove it.
- Hover lift is limited to 2–5px; it never moves surrounding content.

### Project card

- Each card is one link target. The title anchor stretches over the card with an absolute
  pseudo-element; there are no nested links.
- Illustration covers are inline SVG, `aria-hidden`, aspect 16:10, with a tinted dot grid
  behind them. They are illustrations of the idea.
- There are no project screenshots. The SVG artwork carries each project's visual identity.

### Navigation

- Sticky glass pill at the top, 64px high, brand + four links + contact CTA.
- Active route uses `aria-current="page"` with a subtle mint-tinted pill.
- Below 920px the links collapse into a native `<details>` disclosure. The panel uses a
  nearly opaque dark glass background so hero text cannot compete with menu text. Closing a
  choice via JS resets `details.open`; it still works with JavaScript disabled.
- The skip link is the first focusable element and targets `#main-content`.

### Icons

Consistent 24px grid, 1.7px round strokes, inline SVG only. Brand marks use their official
paths. No emoji and no icon font.

## Motion

- Hero entrance: opacity + 18px translate, 720ms, 80–210ms stagger, using
  `cubic-bezier(0.22, 1, 0.36, 1)`.
- Hover feedback: 200–300ms; artwork scales 1.025, not layout size.
- Only motion that conveys hierarchy runs on load.
- `prefers-reduced-motion: reduce` disables animation and smooth scrolling, and all content
  remains at its final, readable state.

## Accessibility and performance checks

- One `<h1>` per route; heading levels increase one step at a time (`h1 → h2 → h3`).
- All content is present in SSR HTML; filters and page navigation work with JavaScript off.
- The landing page and project case studies contain no photographic content images;
  decorative artwork, icons, and background are hidden. The social preview image is
  unchanged and still includes the portrait, with descriptive `og:image:alt` and
  `twitter:image:alt` text.
- tappable targets ≥ 44px; filter chips use links with `aria-current="true"`, not pressed
  state on non-toggle controls.
- axe-core: 0 WCAG A/AA and best-practice violations on all eight routes at 1440px and
  390px (after scroll settles).
- No horizontal overflow at 360, 375, 768, 1024, 1280, or 1440px.
- CSP uses a per-request nonce for scripts; style attributes are allowed. All fonts are
  first-party files.
- Lighthouse 13.9.0 mobile, production SSR build, 2026-12-19: Performance 100, Accessibility
  100, Best Practices 100, SEO 100. LCP 1.2s, TBT 0ms, CLS 0, total weight 261KiB.

Preview captures from the production build: `previews/home-desktop.jpg` and
`previews/home-mobile.jpg`.

## Anti-patterns

- No purple/pink gradient wash, neon outlines, or sci-fi HUD chrome.
- No low-contrast grey-on-dark small labels.
- No emoji icons, no icon-only controls without an accessible name.
- No hover-only information; no animation without a reduced-motion exit.
- No auto-playing carousels; no stock photos of code.
- No invented claims, skill percentages, testimonials, or numerical metrics.
- Avoid AI-sounding phrases and forced three-part lists in interface copy; prefer concrete
  verbs and the person's own voice.

## Content to keep in sync

- `client/src/lib/data/profile.ts`
- `client/src/lib/data/experience.ts`
- `client/src/lib/data/projects.ts`
- `client/src/lib/data/skills.ts`
- `client/src/lib/site.ts`

The canonical locale is English. Project links were checked on 2026-12-19. The portfolio
deliberately has no portrait on the home page and no project screenshots.
