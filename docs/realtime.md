# Realtime

The browser subscribes to chat/{channelId} using PocketBase SSE. The Go subscription hook checks the verified account, active workspace membership and public channel. Each committed message sends only an empty JSON notification to eligible clients. The body is fetched again through the scoped HTTP route.

The visible client refreshes on subscription, reconnect, notification, tab visibility and a 30-second fallback. It replaces the last 50 messages and discards stale responses. Older history can be fetched using the before cursor. This is a latest-window client, not an offline archive. An existing SSE connection may remain open after removal. The server checks access again before sending new signals, and subsequent history reads fail. Previously delivered data cannot be recalled.

Use a single process. The broker is in memory. Test network interruptions and SSE proxy buffering before deployment.
