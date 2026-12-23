# PidanChat Demo
Created by GPT. I’ve never seen this kind of demo format before, it’s absolutely brilliant. I’ve learned a new feature! It honestly never even occurred to me to use a gateway to intercept requests.
Still wow, I am still a beginner at many things.

## AI Introduction
Copy this directory to /opt/pidanchat-demo on a Linux host with Docker Compose
and systemd. The timer assumes Docker is /usr/bin/docker. Keep the directory
root-owned and separate from any persistent PidanChat deployment. For example,
from the repository root run `scp -r deploy/demo root@SERVER:/opt/pidanchat-demo`
for the first install.

Run on the server as root, replacing the sample URL with your HTTPS origin.

```sh
cd /opt/pidanchat-demo
printf 'DEMO_URL=https://demo.example.org\n' > .env
docker compose -p pidanchat-demo up -d
install -m 644 pidanchat-demo.service pidanchat-demo.timer /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now pidanchat-demo.timer
systemctl list-timers pidanchat-demo.timer
```

Proxy the whole site, including /api/, to http://127.0.0.1:18088 using a
host reverse proxy. For containerized proxies, use a shared edge network with
the web service only. Never expose the API directly. Use a different hostname
from production to keep browser storage separate. Set DEMO_PORT in .env if
the loopback port is taken. The demo targets Linux amd64.

Visit / for two public logins. Use separate browser profiles. Everyone can
see messages and impersonate either account. Do not post private information.
Registration, email, account edits and workspace management are blocked at
the demo proxy. The standard SPA may still display those controls. Login
limits may be shared across visitors. Apply per-client limits at the outer
proxy for a public event.

Each API restart discards SQLite on tmpfs, migrates and seeds two verified
accounts, a workspace and a welcome message. Expect a short interruption.
Refresh and sign in again. The reset does not clear browser storage, logs,
screenshots or copies made by visitors. No real SMTP credentials are needed.

To reset immediately run `systemctl start pidanchat-demo.service`. To stop
the demo, disable the timer with `systemctl disable --now pidanchat-demo.timer`
and run `docker compose -p pidanchat-demo down` from this directory.

## Local walkthrough

From deploy/demo on a Linux workstation with user systemd and Docker access,
run `docker compose up -d` and open http://127.0.0.1:18088. Use this transient
timer in place of the server units. Start it once per user manager session.

```sh
systemd-run --user --unit=pidanchat-demo-local --on-calendar=hourly \
  --timer-property=AccuracySec=1s --working-directory="$PWD" \
  /usr/bin/docker compose -p pidanchat-demo restart api
systemctl --user list-timers pidanchat-demo-local.timer
```

Send a message in Demo Lounge. In another terminal check the temporary mount
and trigger the same reset that will happen on the hour.

```sh
docker compose exec api grep ' /app/tmp ' /proc/mounts
systemctl --user start pidanchat-demo-local.service
docker compose logs --tail=30 api
```

Refresh the dashboard and log in again. Only the welcome message should
remain. To stop both the temporary timer and the local demo, run

```sh
systemctl --user stop pidanchat-demo-local.timer
docker compose down
```
