# Design System Master File

> **LOGIC:** When building a specific page, first check `design-system/pages/[page-name].md`.
> If that file exists, its rules **override** this Master file.
> If not, strictly follow the rules below.

---

**Project:** Amarfin
**Generated:** 2026-12-13 18:24:31
**Category:** Personal Finance Tracker
**Design Dials:** Variance 4/10 (Balanced / Modern) | Motion 4/10 (Standard) | Density 6/10 (Standard)

> **Reviewed override (2026-12-13):** the automated pass resolved *Glassmorphism / dark fintech*.
> That conflicts with the explicit brief — soft UI, neumorphic cards, calm soothing light palette.
> Style, colour, shadow and motion sections below are the reviewed replacements, built from the
> `neumorphism` style record plus the "Yoga & Stretching Guide" (sage neutral + calm teal) and
> "Healthcare App" palette records. Every text/background pair was contrast-checked (WCAG AA).

---

## Global Rules

### Color Palette

| Role | Hex | CSS Variable | Contrast check |
|------|-----|--------------|----------------|
| Background | `#F3F1EC` | `--color-background` | warm linen, never pure white |
| Background Deep | `#EAE6DD` | `--color-background-deep` | recessed sections |
| Surface | `#FAF9F5` | `--color-surface` | cards |
| Surface Raised | `#FBFBF8` | `--color-surface-raised` | hover / popovers |
| Foreground | `#1E2A26` | `--color-foreground` | 13.15:1 on background |
| Foreground Soft | `#4C5A54` | `--color-foreground-soft` | 6.42:1 on background |
| Muted Foreground | `#5E6C66` | `--color-muted-foreground` | 4.88:1 on background |
| Primary | `#2F6F5E` | `--color-primary` | 5.23:1 on bg; white on primary 5.91:1 |
| Primary Strong | `#245748` | `--color-primary-strong` | 8.29:1 with white |
| Primary Soft | `#DCE8E1` | `--color-primary-soft` | primary-strong on soft 6.59:1 |
| Accent / Clay | `#A8532F` | `--color-accent` | 4.72:1 on bg; white on clay 5.33:1 |
| Income | `#2A6F52` | `--color-income` | 5.7:1 on background |
| Expense | `#A1522E` | `--color-expense` | 5.1:1 on background |
| Destructive | `#9C3B31` | `--color-destructive` | 6.6:1 on background |
| Border | `#E2DDD2` | `--color-border` | hairline only, never the sole separator |
| Ring | `#2F6F5E` | `--color-ring` | 3px offset ring on every focusable |

**Color Notes:** Sage neutral + calm teal on warm linen. Income and expense never rely on colour
alone — pair with a `+` / `−` sign and a text label.

### Typography

- **Heading Font:** Lora Variable (self-hosted, `@fontsource-variable/lora`)
- **Body Font:** Raleway Variable (self-hosted, `@fontsource-variable/raleway`)
- **Mood:** calm, wellness, natural, trustworthy
- **Loading:** self-hosted, `font-display: swap`, latin subset only. No Google Fonts request.
- **Scale:** display `clamp(2.5rem, 1.6rem + 3.6vw, 4.5rem)`, h1 `clamp(2rem, 1.4rem + 2.4vw, 3.25rem)`,
  h2 `clamp(1.6rem, 1.25rem + 1.4vw, 2.35rem)`, h3 `1.25rem`, body `1rem/1.65`, small `0.875rem`,
  micro `0.78rem` (never body copy below 14px).
- **Numbers:** financial figures use Raleway with `font-variant-numeric: tabular-nums`.

### Spacing Variables

*Density: 6/10 — Standard (dashboard tables use the dense end)*

| Token | Value | Usage |
|-------|-------|-------|
| `--space-xs` | `4px` / `0.25rem` | Tight gaps |
| `--space-sm` | `8px` / `0.5rem` | Icon gaps, inline spacing |
| `--space-md` | `16px` / `1rem` | Standard padding |
| `--space-lg` | `24px` / `1.5rem` | Section padding |
| `--space-xl` | `32px` / `2rem` | Large gaps |
| `--space-2xl` | `48px` / `3rem` | Section margins |
| `--space-3xl` | `64px` / `4rem` | Hero padding |

### Neumorphic Depth

Light source: top-left. Every raised surface pairs a light top-left shadow with a warm dark
bottom-right shadow; interactive elements press *into* the surface with an inset shadow.

| Level | Value | Usage |
|-------|-------|-------|
| `--shadow-raised` | `-6px -6px 14px rgba(255,255,255,0.9), 7px 7px 18px rgba(46,58,52,0.10)` | cards, panels |
| `--shadow-raised-hover` | `-7px -7px 18px rgba(255,255,255,0.95), 10px 10px 26px rgba(46,58,52,0.13)` | card hover |
| `--shadow-inset` | `inset -4px -4px 10px rgba(255,255,255,0.85), inset 4px 4px 10px rgba(46,58,52,0.10)` | pressed buttons, inputs, tracks |
| `--shadow-floating` | `0 18px 40px -18px rgba(35,48,42,0.28)` | popovers, modals |
| `--ring-focus` | `0 0 0 3px #F3F1EC, 0 0 0 6px #2F6F5E` | focus, always visible |

> Neumorphism hides edges by design, so boundaries are reinforced with a 1px `--color-border`
> hairline wherever a surface sits on the same colour. Low-contrast shadows are decoration only:
> text contrast is never sacrificed for the effect.

---

## Component Specs

### Buttons

```css
.btn-primary {
  min-height: 44px;
  padding: 12px 24px;
  background: #2F6F5E;
  color: #FFFFFF;
  border-radius: 14px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: -3px -3px 8px rgba(255,255,255,0.55), 5px 5px 14px rgba(46,58,52,0.18);
  transition: transform 180ms cubic-bezier(0.2,0.7,0.2,1), box-shadow 180ms, background-color 180ms;
}
.btn-primary:hover { background: #245748; }
.btn-primary:active { transform: translateY(1px); box-shadow: var(--shadow-inset); }
.btn-primary:focus-visible { outline: none; box-shadow: var(--ring-focus); }

.btn-quiet {
  min-height: 44px;
  background: #F3F1EC;
  color: #245748;
  border-radius: 14px;
  border: 1px solid #E2DDD2;
  box-shadow: var(--shadow-raised);
}
.btn-quiet:hover { color: #1E2A26; }
.btn-quiet:active { box-shadow: var(--shadow-inset); }
```

### Cards

```css
.card {
  background: #FAF9F5;
  border: 1px solid #E2DDD2;
  border-radius: 16px;
  padding: 24px;
  box-shadow: var(--shadow-raised);
  transition: transform 220ms cubic-bezier(0.2,0.7,0.2,1), box-shadow 220ms;
}
.card-interactive:hover { transform: translateY(-3px); box-shadow: var(--shadow-raised-hover); }
.card-interactive:focus-within { box-shadow: var(--ring-focus); }
```

### Inputs

```css
.input {
  min-height: 44px;
  padding: 12px 16px;
  background: #F3F1EC;
  border: 1px solid #E2DDD2;
  border-radius: 12px;
  font-size: 16px;
  color: #1E2A26;
  box-shadow: var(--shadow-inset);
  transition: border-color 180ms, box-shadow 180ms;
}
.input:focus-visible { outline: none; border-color: #2F6F5E; box-shadow: var(--ring-focus); }
.input[aria-invalid='true'] { border-color: #9C3B31; }
```

### Modals

```css
.modal-overlay { background: rgba(30,42,38,0.38); backdrop-filter: blur(6px); }
.modal {
  background: #FAF9F5;
  border: 1px solid #E2DDD2;
  border-radius: 20px;
  padding: 32px;
  box-shadow: var(--shadow-floating);
  max-width: 520px;
  width: calc(100% - 32px);
}
```

---

## Style Guidelines

**Style:** Neumorphism / Soft UI (light)

**Keywords:** Soft UI, embossed, debossed, convex, concave, soft multi-layer shadow, 14-16px radius,
monochromatic warm neutrals, subtle depth, calm.

**Best For:** Health/wellness, budgeting and tracking, minimal-interaction dashboards.

**Key Effects:** two-shadow depth, pressed inset states, 14-16px radii, no hard lines, restrained
accent colour, generous whitespace.

**Accessibility risk:** high. Mitigations are mandatory:
- text pairs meet 4.5:1 (verified above); muted text is never used below 14px
- `:focus-visible` ring on every interactive element, never removed
- interactive targets at least 44x44px with 8px spacing
- income/expense signalled by sign + label, not colour alone
- `prefers-reduced-motion: reduce` disables all transforms and reveal animation

### Page Pattern

**Pattern Name:** Feature-Rich Showcase + Product Mockup

- **Conversion Strategy:** hero states the outcome, a static dashboard mockup shows the product,
  then a 6-card feature grid, a 3-step "how it works", an insight/rhythm section, FAQ and a closing
  CTA. No autoplay video, no carousel; the mockup is real markup so it is readable, indexable and
  works without JavaScript.
- **CTA Placement:** hero (primary + secondary), after features, closing section, sticky header link.
- **Section Order:** Hero > trust strip > feature showcase > how it works > insight > FAQ > CTA > footer.

---

## Motion

**Soft reveal + press** (Standard) — CSS only, no animation library.

- Reveal: opacity 0→1 and translateY 12px→0, 450ms `cubic-bezier(0.2,0.7,0.2,1)`, stagger 60ms.
- Hover: translateY(-3px) / shadow lift, 220ms.
- Press: inset shadow, 120ms.
- Page transitions: none (instant navigation), respect `prefers-reduced-motion`.

```css
@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after { animation-duration: 0.01ms !important; transition-duration: 0.01ms !important; }
}
```

- ✅ Reveal once, above the fold only, using `animation` that ends in the final state.
- ❌ Don't animate width/height, don't stagger dense data tables, don't animate on scroll jank.
- ⚡ Use `transform` + `opacity` only; keep the main-thread budget.

---

## Anti-Patterns (Do NOT Use)

- ❌ Pure white backgrounds
- ❌ Glassmorphism / frosted cards mixed with neumorphism
- ❌ Dark neon fintech gradients
- ❌ Low-contrast pastel text on pastel surfaces

### Additional Forbidden Patterns

- ❌ **Emojis as icons** — Use inline SVG (Lucide-style, 1.75 stroke)
- ❌ **Missing cursor:pointer** — All clickable elements must have cursor:pointer
- ❌ **Layout-shifting hovers** — Avoid scale transforms that shift layout
- ❌ **Low contrast text** — Maintain 4.5:1 minimum contrast ratio
- ❌ **Instant state changes** — Always use transitions (150-300ms)
- ❌ **Invisible focus states** — Focus states must be visible for a11y
- ❌ **Icon-only buttons without a label** — Always `aria-label` + tooltip/title

---

## Pre-Delivery Checklist

Before delivering any UI code, verify:

- [ ] No emojis used as icons (use SVG instead)
- [ ] All icons from consistent icon set (Lucide-style)
- [ ] `cursor-pointer` on all clickable elements
- [ ] Hover states with smooth transitions (150-300ms)
- [ ] Light mode: text contrast 4.5:1 minimum
- [ ] Focus states visible for keyboard navigation
- [ ] `prefers-reduced-motion` respected
- [ ] Responsive: 375px, 768px, 1024px, 1440px
- [ ] No content hidden behind fixed navbars
- [ ] No horizontal scroll on mobile
