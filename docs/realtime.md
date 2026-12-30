# Realtime

The browser subscribes to the messages collection with the active channel filter and requests message content, sender details, IDs and timestamps. The messages list rule checks the verified account, active membership, public channel and empty topic for delivery. Channel filters only reduce traffic. They do not grant access.

The client applies create, update and delete events locally. Soft deletion arrives as an update with a replacement body. The client fetches the newest 50 messages on subscription, reconnect, visibility change or a 30-second fallback. The browser keeps older pages and follows the before cursor until a refresh overlaps the last known message or reaches the beginning. Scrolling near the top loads 50 older messages at a time and keeps the previous first message in place. Failed history requests can be retried. Changing channels aborts outstanding reads, resets pagination and releases the old subscription. Removed members lose access to future records and history. Previously received data cannot be recalled.

Run one process per data directory and disable proxy buffering for /api/realtime.
