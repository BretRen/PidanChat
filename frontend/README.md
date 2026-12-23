# PidanChat frontend

A static SvelteKit SPA using Tailwind CSS and DaisyUI. The page structure and DaisyUI
styling are based on [Pdnode Shorturl](https://git.pdnode.com/Pdnode/shorturl); see `NOTICE.md` and
`LICENSE` for the AGPL-3.0 attribution.

## Run it

```bash
cd frontend
pnpm install
pnpm dev
```

Open <http://localhost:5173>. Vite proxies `/api` to the AdonisJS API on
<http://localhost:3333>.

Useful checks:

```bash
pnpm check
pnpm lint
pnpm build
```

## SPA deployment

The root layout disables SSR and prerendering. The static adapter in
`vite.config.ts` emits `build/index.html` and client assets. Deploy the contents of
`build/` to a static host. No SvelteKit application server is required in production.

Apply routing rules in this order:

1. Forward `/api/*` to AdonisJS, preserving the path, method, authorization header and
   response status. Never replace API errors with the SPA shell.
2. Serve existing assets directly. Missing assets under `/_app/` should return 404.
3. Fall back to `/index.html` for browser navigation, including a refresh on
   `/workspaces/<id>` and email links to `/verify-email?token=...`. Preserve the URL.

The Vite development proxy does not ship with the static files. Set the API's
`FRONTEND_URL` to the public web origin for verification links. Verify direct page
loads and an API 404 independently after deployment.

Use universal `+layout.ts` and `+page.ts` loaders for browser data and SvelteKit
navigation for internal transitions. Keep request-time server handlers, secrets,
authentication checks and tenant authorization in AdonisJS. The current bearer
token is shared by same-origin tabs through localStorage. Use separate browser
profiles when testing two accounts.
