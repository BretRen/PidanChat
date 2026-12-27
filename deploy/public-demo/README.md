# PidanChat shared demo

Use a separate hostname and a dedicated Docker Compose project. Both demo users are public. Anyone with the owner login can change or delete the sample workspace until reset. Never put private information, production data, or real SMTP credentials in the template.

## First launch

From this directory on a Linux server with Docker Compose and host Caddy, replace the example hostname with your public DNS name.

```sh
printf 'DEMO_URL=https://demo.example.com\nTEMPLATE_VERSION=v1\n' > .env
docker compose build demo
docker compose run --rm --no-deps seed
./reset.sh
docker compose logs --tail=20 demo
```

The offline seed creates the snapshot once, refuses to overwrite it and shuts down before the snapshot is published. Rate limiting is enabled. The users are verified, SMTP is disabled, and the internal PocketBase superuser gets a random password. There is no public PocketBase dashboard. Only expose Caddy, never the direct backend port.

| Public login | Password |
| --- | --- |
| owner@example.com | PidanDemo2026! |
| member@example.com | PidanDemo2026! |

## Caddy

Copy the site block from Caddyfile into the host Caddy configuration, changing the hostname to match DEMO_URL. Preserve existing sites. Validate and reload the configuration.

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Check /_/ and /api/settings return 404. Registration, password reset, profile writes and native record routes are blocked. The regular frontend still displays some of these controls. The public API includes workspace actions, realtime, password login and auth refresh. Only use this configuration for the demo.

## Hourly reset

Run `crontab -e` as a user with Docker access. Use the absolute path to the local checkout and include Docker in PATH.

```cron
PATH=/usr/local/bin:/usr/bin:/bin
0 * * * * /opt/PidanChat/deploy/public-demo/reset.sh
```

The cron job recreates only the demo service using its local image. The writable tmpfs is discarded and the new container copies the read-only snapshot. Restarting the service also loses changes. Existing browser sessions may need a refresh. Resetting restores the same token keys, so it does not invalidate every previously issued token.

## Refresh the template

After changing the public URL, sample data or migrations, increment TEMPLATE_VERSION in .env, rebuild, run seed, then run reset.sh. Keep the old volume until the new template has been verified. Do not run seed against a production volume.
