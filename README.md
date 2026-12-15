# uppies

uppies is a self-hosted uptime monitor with **a public status page for each project**. the same monitor can appear on several pages, and the homepage shows uptime and recent incidents across them.

[see it live](https://status.ryana.dev/) • [try the demo](https://tryuppies.ryana.dev/) • [user guide](https://uppies.ryana.dev/docs/) • [api reference](https://uppies.ryana.dev/api/)

![Uppies homepage with uptime bars for Linkbed, Pawl and Domains](docs/status-page.png)

## features
- monitor websites, dns, mail servers, databases and [docker or podman containers](#container-monitors)
- catch missed jobs and certificates about to expire
- send alerts to discord, slack, email* (requires setup) or a webhook
- send a heartbeat to another monitor to check on uppies itself
- give each project its own domain and branding
- 88x31 badges for your monitors/status pages
- very customizable!!
- granular as much as you want it to be
- clean ui (i am still working on it)
- fast
- uppies

## run it!

```sh
git clone https://github.com/schmayterling/uppies.git
cd uppies
docker compose -f compose.sqlite.yaml up -d
```

to build from source, use go 1.27.4 or newer.

```sh
go build -o uppies ./cmd/uppies
./uppies -addr 127.0.0.1:8080 -db uppies.db
```

open [localhost:8080](http://localhost:8080) to create your admin account, then add a monitor and put it on a status page.

for a public install, use an https reverse proxy that forwards `Host` and `X-Forwarded-Proto`.

if you forget your password, `reset-password` prints a new one and signs the account out everywhere. point it at the server's database, and add `-db-backend` if the server uses one.

```sh
docker compose -f compose.sqlite.yaml exec uppies /uppies reset-password -db /data/uppies.db <username>
./uppies reset-password -db uppies.db <username>
```

## container monitors

set one environment variable per engine on the uppies server, then restart it. use the socket path as seen by uppies. for [podman](https://docs.podman.io/en/latest/markdown/podman-system-service.1.html), enable `podman.socket` and use its docker-compatible api.

```sh
export UPPIES_CONTAINER_HOST_LOCAL=unix:///var/run/docker.sock
export UPPIES_CONTAINER_HOST_ROOTLESS=unix:///run/user/1000/podman/podman.sock
export UPPIES_CONTAINER_HOST_REMOTE=https://inspect.example.com
```

for compose, mount an existing inspection proxy socket and set `INSPECT_GID` to its numeric group id. the image runs as a non-root user. merge this override with your existing compose file.

```yaml
services:
  uppies:
    environment:
      UPPIES_CONTAINER_HOST_LOCAL: unix:///run/inspect.sock
    volumes:
      - /run/inspect.sock:/run/inspect.sock:ro
    group_add:
      - "${INSPECT_GID:?set the socket group ID}"
```

choose **docker or podman container**. target `local/web`, `rootless/worker` or `remote/<container-id>`. the host alias starts with a lowercase letter and can contain lowercase letters, digits and underscores. use a name to follow a container across replacements.

**engine access is privileged.** prefer a proxy restricted to `GET /v1.44/containers/{id}/json` for approved containers. a read-only socket mount still allows api writes. anyone who can create monitors can check containers on configured hosts. [protect the daemon](https://docs.docker.com/engine/security/protect-access/) and keep plaintext `tcp://host:port` or `http://` behind a trusted local proxy. https uses system trust roots. client certificates are unsupported.

[roadmap](ROADMAP.md)

## license

uppies is licensed under the [mit License](LICENSE).
