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

## Forgejo

Review the [Plus terms](https://plus.adonisjs.com/terms) before distribution.
Keep API and web images and build caches local pending redistribution clearance.
Only the gateway target below contains nginx and its configuration alone.
It requires a separate static application and an API service named api on port 3333.

After reviewing the public visibility of the package owner, use a Forgejo
personal access token with write:package at the password prompt.

```sh
image=git.pdnode.com/pdnode/chatroom-gateway:0.1.0
docker build --target gateway -t "$image" .
docker login git.pdnode.com -u Pdnode
docker push "$image"
docker logout git.pdnode.com
docker --config "$(mktemp -d)" pull "$image"
```

Link the package to the repository under package settings. Review the entire
Git history for credentials and licensed files before making a repository public.
Check the tracked .flow/review.yml and generated Flow instructions in particular.
Publish a release from a reviewed tag such as v0.1.0. Include setup instructions
and Plus prerequisites. Do not upload dependencies, compiled bundles, secrets or
database files. Check the release and source archive in a signed-out browser.

## Forgejo Actions

The [workflow](../.forgejo/workflows/chatroom.yml) runs checks on main pushes,
v-prefixed tag pushes and manual dispatch. Existing global runners labelled
`docker` can run the Node 26 job without host Docker access. Use only trusted
runners and restrict who can edit workflows, push tags and dispatch jobs.

1. Enable Actions. Add the repository Actions secret `PLUS_NPMRC` containing
   only the Plus registry credential in npmrc format. Do not add the entire
   user configuration. Run the workflow manually on main after pushing it.
2. API and web checks run concurrently in a single disposable container.
   The API uses test.sqlite3 in that checkout. The two builds validate the
   source. Neither dependencies nor compiled bundles are published. Each
   fresh job installs locked dependencies without a shared private cache.
3. Protect v* tags. Push a reviewed version tag to publish a source archive,
   SHA256SUMS and up to 50 commit subjects since the previous reachable version.
   The release job uses Forgejo's job token and requires release write access.
   The source archive is built from tracked paths at the tagged revision.
   Review all tracked files before publishing, including Forgejo's own archives.
4. Leave CHATROOM_DEPLOY unset for global runners. To deploy main pushes,
   use a dedicated, trusted repository runner labelled chatroom:host on the
   deployment machine with Git, Node, Docker Buildx, Compose and curl. Host
   execution has no isolation. Restrict workflows and do not expose production
   secrets in repositories with untrusted workflow authors.
5. Optional deployment uses the multiline secret CHATROOM_PRODUCTION_ENV based
   on deploy/env.example. Set the Actions variable CHATROOM_PROJECT to the
   existing project name from docker compose ls (default chatroom for new
   hosts). A different name selects another database volume. Back up data,
   set WEB_PORT if necessary and enable CHATROOM_DEPLOY=true. The host builds
   SHA-tagged images using its own cache, runs migrations and probes the API
   and homepage. Failed probes do not roll back containers or migrations.
