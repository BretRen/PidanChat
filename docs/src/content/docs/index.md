---
title: PidanChat documentation
description: Run your own PidanChat server and build clients for its workspace API.
---

PidanChat runs the web client, chat API and documentation in one Go process.

## Run a local instance

From a checkout with Docker Compose installed, run:

```sh
docker compose up --build
```

Open [the local server](http://127.0.0.1:8090/). Follow the installer link in the server log to create a superuser. Read [Operations](/docs/deployment/) before publishing your instance.

## Build a client

Start with [authentication and response formats](/docs/api/), then browse the
[API reference](/docs/reference/) or download the [OpenAPI document](/docs/openapi.json).
The reference covers the custom Go routes under `/api/v1`. PocketBase provides the account and realtime APIs separately.

Read [Authorization](/docs/authorization/) for membership rules and
[Realtime](/docs/realtime/) for message delivery and reconnect behavior.
