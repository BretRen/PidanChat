# Operations

Run the binary with an explicit persistent --dir. The [Compose service](../compose.yaml) binds 127.0.0.1:8090 and stores data in pidanchat_go. The image runs as UID 10001. The old two-container AdonisJS deployment and automated rollout are not used on this branch.

Set the public URL and SMTP in /_/. Restrict that dashboard, use TLS, redact sensitive URL data and disable proxy buffering for /api/realtime. Verify /api/health, a direct /dashboard load, account recovery and two-client chat. Back up the whole stopped data directory before upgrades and test restores in a separate directory.

The [Forgejo workflow](../.forgejo/workflows/pidanchat.yml) checks the backend and SPA and uploads standalone artifacts only on v* tag pushes. It does not deploy. Build locally using [the README](../README.md) followed by `sh deploy/release.sh`. Linux amd64/arm64, Windows amd64 and macOS arm64 artifacts and SHA256SUMS go to dist/release. macOS and Windows builds are unsigned. Publish matching source with releases.
