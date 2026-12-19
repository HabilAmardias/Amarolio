# Amarolio portfolio

The personal portfolio of Muhammad Habil Amardias, rebuilt as a SvelteKit 3 app with SSR.
It replaces the previous React/Vite/MUI/Jotai client while keeping the public URLs.

## Run locally

Requires Node 22 or newer and pnpm 11.28.5.

```sh
pnpm install
pnpm dev        # http://localhost:5173
pnpm check      # svelte-check
pnpm build      # Node SSR bundle in build/
pnpm start      # node build, port 3000 by default
```

The app needs no environment variables. The canonical domain, profile links, and project
links are plain data in `src/lib/site.ts` and `src/lib/data/`.

## Routes

| Route | Rendering |
| --- | --- |
| `/` | Hero, featured work, experience preview, skills |
| `/projects` | All four projects, with server-filtered category links |
| `/projects/[slug]` | Four SSR case-study pages |
| `/experience` | Full work history and education |
| `/sitemap.xml` | Generated from the project data |

## Rendering and behaviour

- SSR is enabled in `src/routes/+layout.ts`; the production bundle uses
  `@sveltejs/adapter-node`.
- The hero, content sections, project cards, and case studies are real server-rendered
  markup. There is no client-side data fetch needed to read the page.
- Project filters are links with a `focus` query parameter. `+page.server.ts` validates the
  category and returns the filtered list, so filtering works without JavaScript.
- The mobile navigation uses a native `<details>` disclosure and closes after a link is
  chosen.
- Project artwork is inline SVG, so the landing and project pages need no photographic
  assets. The fonts (Newsreader and Manrope) are self-hosted through Fontsource.
- Security headers live in `src/hooks.server.ts`. The CSP is configured in
  `vite.config.ts`; scripts use SvelteKit's per-request nonce, and inline styles are allowed
  for Svelte's component style attributes.

## Where content lives

- `src/lib/data/profile.ts` — name, headline, location, links, education
- `src/lib/data/experience.ts` — roles and outcomes
- `src/lib/data/projects.ts` — project list, case-study copy, links, categories
- `src/lib/data/skills.ts` — grouped skills
- `src/lib/site.ts` — canonical URL and default metadata
- `src/lib/components/` — reusable UI, including the project artwork and icons
- `static/` — favicon, social image, robots.txt

Project titles and links come from the monorepo README, the project source, the attached
resume, and the existing portfolio.

## Deploy

The Dockerfile builds with Node 24 Alpine, copies only the server bundle into the runtime
stage, and runs as the `node` user on port 3000.

```sh
docker build -t amarolio-client .
docker run --rm -p 5173:3000 amarolio-client
```

Both Compose files map `${AMAROLIO_CLIENT_PORT}` to container port 3000. The production
service sets `ORIGIN=https://amarolio.id`; the development service uses a local fallback.
The existing GitHub Actions job can keep publishing the image at the same tag.
