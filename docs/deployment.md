# Single-host deployment

Use Docker Compose with BuildKit. Both builds require a licensed Plus installation.
The Svelte password field imports Persona from the project root. Use a dedicated
npmrc containing only the Plus registry credential and keep it outside the repo.
Compose mounts it as a build secret (default `~/.npmrc`).

```sh
cp deploy/env.example .env.production.local
chmod 600 .env.production.local
openssl rand -hex 32
```

Set APP_KEY to the generated value once. Keep it stable across deployments.
Set both URL variables to the same public HTTPS origin, without a trailing slash.
Configure SMTP credentials and sender. Use a reachable SMTP hostname, since
localhost inside the API container refers to the API itself.

```sh
export PLUS_NPMRC="$HOME/.npmrc"
docker compose config --quiet
docker compose up -d --build
docker compose logs --tail=30 api
curl -i http://127.0.0.1:8080/api/v1/account/profile
```

Expect JSON with status 401 without a bearer token. Proxy the entire site from
your TLS endpoint to 127.0.0.1:8080. Redact invite and verification paths in
upstream logs. WEB_PORT changes the loopback binding. Keep one API instance.
Startup runs migrations automatically. The named data volume starts empty and
does not import the local development database. Keep the Compose project name
stable, back up the stopped database before upgrades and avoid deleting volumes.

## Forgejo registry images

For a published release, download compose.yaml and env.example from its assets.
Copy env.example to .env.production.local and fill in the values described above.
Run `docker compose pull` and `docker compose up -d`. No Plus token is needed
on the deployment host. The repository equivalent is
`PIDANCHAT_VERSION=0.1.0 docker compose -f compose.registry.yaml up -d`.
Use a fixed project name to keep the same SQLite volume.

The release workflow publishes both images for the runner's native platform.
Stable versions also update latest. Prerelease tags only publish their own version.
Publishing the two images is sequential, so retry the same tag if interrupted.
The API includes Persona and the web bundle includes its password helper.
The installed MIT notice and the [Plus terms](https://plus.adonisjs.com/terms)
differ on distribution. Retain license notices and track vendor clarification.

## Forgejo Actions

The [workflow](../.forgejo/workflows/pidanchat.yml) runs checks on main pushes,
v-prefixed tag pushes and manual dispatch. Existing global runners labelled
`docker` can run the Node 26 job without host Docker access. Use only trusted
runners and restrict who can edit workflows, push tags and dispatch jobs.

1. Enable Actions. Add the repository Actions secret `PLUS_NPMRC` containing
   the raw Plus registry token or a literal npmrc entry
   `//plus.adonisjs.com/registry/:_authToken=<token>`. Replace the placeholder
   with the token. An environment variable reference will not work. A Forgejo
   package token cannot authenticate to Plus. For a 401 on an existing tag,
   use the literal npmrc entry and rerun the failed job. Run the workflow manually on main after pushing it.
2. API and web checks run concurrently in a single disposable container.
   The API uses test.sqlite3 in that checkout. The two builds validate the
   source. Main pushes do not publish images. Each
   fresh job installs locked dependencies without a shared private cache.
3. Protect v* tags. Set REGISTRY_TOKEN (write:package) for Pdnode, or set
   REGISTRY_USER for another authorized account. Images require a dedicated
   repository runner labelled `pidanchat-images`. See [Compose](../deploy/image-runner/compose.yaml)
   and [runner configuration](../deploy/image-runner/config.example.yml). Copy the
   example to config.yml outside the checkout and enter the repository runner
   credentials. Keep the privileged DinD engine isolated from untrusted jobs.
   Avoid mounting a production Docker socket on global runners.
   Push a reviewed tag such as v0.1.0 to publish images, then a source archive,
   version-pinned compose.yaml, env.example,
   SHA256SUMS and up to 50 commit subjects since the previous reachable version.
   The release job uses Forgejo's job token and requires release write access.
   The source archive is built from tracked paths at the tagged revision.
   Review all tracked files before publishing, including Forgejo's own archives.
4. Leave PIDANCHAT_DEPLOY unset for global runners. To deploy main pushes,
   use a dedicated, trusted repository runner labelled pidanchat:host on the
   deployment machine with Git, Node, Docker Buildx, Compose and curl. Host
   execution has no isolation. Restrict workflows and do not expose production
   secrets in repositories with untrusted workflow authors.
5. Optional deployment uses the multiline secret PIDANCHAT_PRODUCTION_ENV based
   on deploy/env.example. Set the Actions variable PIDANCHAT_PROJECT to the
   existing project name from docker compose ls (default pidanchat for new
   hosts). A different name selects another database volume. Back up data,
   set WEB_PORT if necessary and enable PIDANCHAT_DEPLOY=true. The host builds
   SHA-tagged images using its own cache, runs migrations and probes the API
   and homepage. Failed probes do not roll back containers or migrations.

## Public demo

See the [isolated hourly demo](../deploy/demo/README.md) for two shared accounts, a disposable SQLite database and the systemd timer.
