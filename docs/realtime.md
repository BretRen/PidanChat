# Realtime

The browser subscribes to the messages collection with the active channel filter and requests only the record ID. The messages list rule checks the verified account, active membership, public channel and empty topic for delivery. Channel filters only reduce traffic. They do not grant access.

The client reloads the newest 50 messages through the scoped HTTP endpoint after a record event, subscription, reconnect, visibility change or 30-second fallback. Changing channels releases the old subscription. Removed members lose access to future records and history. Previously received data cannot be recalled.

Run one process per data directory and disable proxy buffering for /api/realtime.
