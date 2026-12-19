# Amarolio

Monorepo for Muhammad Habil Amardias's portfolio and the services behind it.

## Apps

### Portfolio (`client/`)
SvelteKit 3 with SSR and `adapter-node`. Server-rendered home, projects, project case studies, and experience pages. Runs at amarolio.id.

### Amary URL shortener
Three parts:

- `amary/`: Go service on Gin. Stores long URLs, converts IDs into Base62 short codes, and records visits. PostgreSQL holds links and visit records; Redis caches lookups. Custom codes and expiry are supported.
- `amary-client/`: React client. Anonymous links expire after 24 hours; signed-in users choose their own expiry.
- `amary-redirect/`: React page that resolves a short slug and forwards the visitor.

### Auth service (`auth/`)
Go service on Fiber. Handles registration, email verification, password and OTP sign-in, token refresh, and password reset. The service hashes passwords with Argon2id. Access tokens last 15 minutes and refresh tokens last 7 days. PostgreSQL stores users and OTP challenges. Redis caches users and counts failed sign-in attempts; three failures lock the account for an hour.

### Auth client (`auth-client/`)
React app that centralizes sign-in. A service sends the user here with a `redirect_uri`, and the client returns them after password, OTP, or registration. Signed-in users see their account, a logout button, and links to the Amarolio apps. Runs at auth.amarolio.id.

### Amarfin personal finance

- `amarfin/`: Go service (SQLite) that stores transactions, categories, schedulers, and RBAC roles. Totals are grouped by day, week, and month in the caller's IANA timezone.
- `amarfin-client/`: SvelteKit 3 app. The landing page is server-rendered and hydrated for SEO; `/app` is a client-only dashboard with period totals, a category pie chart, and the latest 10 transactions; `/transactions` holds the cursor-paginated list with add/edit/delete dialogs. Categories are read-only for the default `user` role (RBAC), while the admin console owns their create/update/delete. Runs at amarfin.amarolio.id.
- `amarfin-admin-client/`: SvelteKit 3 SPA (adapter-static, `200.html` fallback) for operators. Current admin privileges cover transaction categories only: create, read, rename, and delete, plus console settings, all client-rendered. Runs at amarfin-admin.amarolio.id.

Both clients reuse the auth-client flow: `auth-client` validates `redirect_uri` against `VITE_ALLOWED_REDIRECT_ORIGINS`, and the session cookies are scoped to `.amarolio.id`.

### API gateway (`gateway/`)
Go service on Fiber v3. Fronts the clients and proxies to `amary` and `auth`. Verifies JWT cookies, checks Cloudflare Turnstile, and rate limits each caller: 5 requests per second per IP for anonymous traffic, 20 per second per account for signed-in users. The gateway reads the client IP from `X-Real-IP`.

## Tech stack

| Path | Language | Framework | Data |
|------|----------|-----------|------|
| client | TypeScript | SvelteKit 3 (SSR), adapter-node | - |
| amary | Go | Gin | PostgreSQL, Redis |
| amary-client | TypeScript | React, Vite, Material UI | - |
| amary-redirect | TypeScript | React, Vite | - |
| auth-client | TypeScript | React, Vite, Material UI | - |
| amarfin-client | TypeScript | SvelteKit 3 (SSR + CSR), adapter-node | - |
| amarfin-admin-client | TypeScript | SvelteKit 3 (SPA), adapter-static | - |
| auth | Go | Fiber v3 | PostgreSQL, Redis |
| gateway | Go | Fiber v3 | - |

## Hosts

| Host | App | Dev port |
|------|-----|----------|
| amarolio.id | portfolio | 5173 |
| amary.amarolio.id | amary-client | 4173 |
| amary.id | amary-redirect | 8000 |
| auth.amarolio.id | auth-client | 4000 |
| amarfin.amarolio.id | amarfin-client | 5180 |
| amarfin-admin.amarolio.id | amarfin-admin-client | 5181 |
| api.amarolio.id | gateway | 3000 |

## Auth flow

1. A client redirects the user to `auth.amarolio.id` with a `redirect_uri`.
2. Registration goes through `/register`, and the service emails a verification link. `/verify` activates the account.
3. Sign-in starts at `/prelogin` with the email and password. The service emails a one-time code, and `/login` exchanges it for access and refresh cookies.
4. Password reset starts at `/reset-password/send`, which emails a link. `/reset-password` stores the new password and clears the session cookies.
5. The auth client checks `redirect_uri` against a configured allowlist, then sends the user back.
6. When an Amarfin API call returns `40102` (expired access token), the client POSTs `/api/v1/refresh`, shares one in-flight refresh across concurrent calls, and retries the original request. Only a rejected refresh sends the user through auth-client `logout`; a transient refresh failure shows a retryable error instead of signing them out. The gateway and auth service must use the same token `for` claim values (1 = auth, 2 = refresh).

## Development

Docker Compose runs the stack. The Makefile wraps the common commands.

```bash
make build-amarolio   # gateway and portfolio
make build-amary      # shortener service, client, redirect
make build-auth       # auth service, stores, auth client
make build-amarfin    # amarfin service, client, admin console
```

Each client that needs build-time Vite config owns its `.env` in its app directory
(`amarfin-client/.env`, `amarfin-admin-client/.env`, `auth-client/.env`), the same pattern
as `amary-client`. In CI the deploy workflow writes those files from the
`PROD_CLIENT_ENV` secret before building. The portfolio needs no build-time env: its
content, canonical URL, and project links live in `client/src/lib/`.

Compose supplies runtime values (`PORT`, `ORIGIN`, `API_INTERNAL_URL`) from the root env
files. `amarfin-client` and `client` both use `adapter-node` for SSR and listen on port
3000 inside their containers.

`docker-compose.dev.yaml` builds images from local source. `docker-compose.yaml` pulls prebuilt images. Use `make start-*` and `make stop-*` to run each app.
