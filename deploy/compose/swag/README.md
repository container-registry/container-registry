# Harbor behind SWAG

[SWAG](https://docs.linuxserver.io/images/docker-swag/) is nginx, automatic Let's Encrypt
certificates and fail2ban in one container. It is the light option: **it does not inspect
requests, so it does not block attacks such as SQL injection**. If Harbor is open to the
internet, prefer the [firewall](../waf/README.md). SWAG fits when you already use it, or when
automatic HTTPS and bans for password guessing are enough.

It is opt-in, the default compose file does not change. The portal no longer publishes a port.

## Start

Requirements: Compose v2.24.4+, a domain that points to this host, and ports 80 and 443 reachable
from the internet. There is no self-signed mode: without a valid certificate SWAG does not serve
anything. Set up `.env` and the two key files as in the [Quick Start](../README.md#quick-start).
`TLS_CERT` and `TLS_KEY` are not used.

1. Add to `.env`:

   ```bash
   EXT_ENDPOINT=https://registry.example.com
   SWAG_DOMAIN=registry.example.com
   SWAG_EMAIL=you@example.com
   # Trial certificate first: Let's Encrypt limits failed attempts
   SWAG_STAGING=true
   ```

2. Start, and wait for `Server ready` in the log:

   ```bash
   cd deploy/compose
   docker compose -f docker-compose.yaml -f docker-compose.swag.yaml up -d --remove-orphans
   docker compose -f docker-compose.yaml -f docker-compose.swag.yaml logs -f swag
   ```

3. Remove `SWAG_STAGING` from `.env` and run the `up -d` command again. SWAG now gets the real
   certificate.

4. Check it:

   ```bash
   curl https://registry.example.com/api/v2.0/ping    # Pong
   docker login registry.example.com
   ```

Use both `-f` options for every later command too, or set
`COMPOSE_FILE=docker-compose.yaml:docker-compose.swag.yaml` in `.env`.
With `-f`, Compose no longer loads a `docker-compose.override.yaml` by itself. When you have one, add
`-f docker-compose.override.yaml` before `-f docker-compose.swag.yaml`, not after it: the last file
wins, and ports for the portal in your override would open a way around the proxy.

The log says that permissions of three files could not be set. That is expected: they are mounted
read-only from this folder.

## Settings

| Variable | Default | Meaning |
|---|---|---|
| `SWAG_DOMAIN` | `registry.example.com` | Host name in `EXT_ENDPOINT` |
| `SWAG_EMAIL` | empty | Address for the Let's Encrypt account |
| `SWAG_STAGING` | `false` | `true` gets a trial certificate that browsers do not trust |

If port 80 cannot be opened, SWAG can also prove the domain through DNS, see the
[SWAG documentation](https://docs.linuxserver.io/images/docker-swag/). Not tested with Harbor.

HTTP is redirected to port 443. For another `PORT_HTTPS`, add the port to the redirect in
[`harbor.conf`](harbor.conf).

## Who gets banned

- 10 wrong passwords or robot secrets in 10 minutes, from the sign-in page, `docker login` or a CI
  job, ban the address for an hour. It then cannot connect at all.
- Normal Docker use is not counted. SWAG's own default rules are replaced, because they ban after
  five `docker pull`s.
- Private addresses are never banned. If `access.log` shows only private addresses for visitors
  from the internet, Docker or another proxy hides the real ones and no ban works.
- Requests with a password are also limited to 10 per second and address, with bursts of 100.
  Harbor answers some API calls with `200` even for a wrong password, and fail2ban cannot see those.
  Raise `rate` in [`harbor.conf`](harbor.conf) when many CI jobs share one address.

Change the numbers in [`jail.local`](jail.local), then recreate the `swag` service.

## Commands

`docker compose` stands for the command with both `-f` options.

```bash
# who is banned
docker compose exec swag fail2ban-client status harbor-login
# remove a ban
docker compose exec swag fail2ban-client unban 203.0.113.7
# who connects
docker compose exec swag tail -f /config/log/nginx/access.log
```

## Good to know

- **No certificate:** the container keeps running but does not answer. Look for
  `ERROR: Cert does not exist` in its log, fix DNS or the port, and recreate the service.
- **Renewal** stops nginx for a few seconds. An upload at that moment fails and has to
  be repeated.
- A very fast burst can try about 100 passwords before the ban starts.
