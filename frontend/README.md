# ChatRoom frontend

A SvelteKit (SPA) + Tailwind CSS + DaisyUI landing-page scaffold. The page structure and DaisyUI
styling are based on [Pdnode Shorturl](https://git.pdnode.com/Pdnode/shorturl); see `NOTICE.md` and
`LICENSE` for the AGPL-3.0 attribution.

## Run it

```bash
cd frontend
pnpm install
pnpm dev
```

Open <http://localhost:5173>. Vite proxies `/api` and `/hubs` to the ASP.NET Core app on
<http://127.0.0.1:5161>.

Useful checks:

```bash
pnpm check
pnpm lint
pnpm build
```

## What is intentionally missing

This is a visual skeleton, not a working auth or chat client. The following were removed or never
added:

- login/register behavior and auth state
- API calls, token storage, profile editing, and logout
- SignalR connections and message handling
- theme toggle persistence (DaisyUI still follows the OS color-scheme preference)
- forms, data tables, and other business interactions

`/login` and `/register` exist as static placeholder pages with no form or API call. Replace their
content when you add authentication. Edit `src/routes/+page.svelte` for the landing content and
`src/lib/components/Header.svelte` / `Footer.svelte` for the shell.
