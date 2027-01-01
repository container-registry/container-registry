# Harbor behind a Web Application Firewall

For a Harbor that is reachable from the internet without other protection in front of it.
It is opt-in: the default compose file does not change. The firewall gets the HTTPS
certificate, blocks common attacks with the OWASP Core Rule Set (CRS) and limits password
guessing. The portal no longer publishes a port, so nothing goes around the firewall.

Two variants use the same Harbor tuning, [`harbor-crs.conf`](harbor-crs.conf):

| | `docker-compose.waf.yaml` (recommended) | `docker-compose.bunkerweb.yaml` |
|---|---|---|
| Built on | Caddy, Coraza | BunkerWeb: nginx, ModSecurity |
| Extra containers | 1, built locally | 2, prebuilt |
| Licence | Apache-2.0 | AGPL-3.0, unmodified upstream images |
| Attacks in upload and package URLs | blocked | not inspected |
| Flood of large API requests | others can still work | Harbor can hang for everyone |
| Limits password guessing | sign-in page, `docker login`, API | sign-in page only |
| Bans attackers, blocks countries | no | yes |

## Start

Requirements: Compose v2.24.4+, a domain that points to this host, and ports 80 and 443
reachable from the internet for the certificate. Set up `.env` and the two key files as in
the [Quick Start](../README.md#quick-start). `TLS_CERT` and `TLS_KEY` are not used.

```bash
cd deploy/compose
docker compose -f docker-compose.yaml -f docker-compose.waf.yaml up -d --build --remove-orphans
```

The first start builds the image, which takes a few minutes. Use both `-f` options for every
later command too, or set `COMPOSE_FILE=docker-compose.yaml:docker-compose.waf.yaml` in `.env`.
With `-f`, Compose no longer loads a `docker-compose.override.yaml` by itself. When you have one, add
`-f docker-compose.override.yaml` before `-f docker-compose.waf.yaml`, not after it: the last file
wins, and ports for the portal in your override would open a way around the firewall.

Check that Harbor works and attacks are blocked:

```bash
HARBOR_PASSWORD='<admin password>' waf/test.sh https://registry.example.com
```

## Settings

Add these to `.env` when the default does not fit.

| Variable | Default | Meaning |
|---|---|---|
| `WAF_TLS` | empty | Empty: automatic certificate. Or an e-mail address for the ACME account, `internal` for a home network without a public domain, or `/certs/tls.crt /certs/tls.key` for files in `config/certs` |
| `WAF_MODE` | `On` | `DetectionOnly` logs attacks and lets them through |
| `WAF_LOGIN_RATE` | `10` | Sign-in attempts per minute and address |
| `WAF_AUTH_RATE` | `600` | Requests with a password or robot secret per minute and address. Raise it when many CI jobs share one address |
| `WAF_RATE` | `6000` | All requests per minute and address |
| `WAF_LARGE_RATE` | `30` | API requests over 10 KB per minute and address |
| `WAF_BODY_LIMIT` | `131072` | Largest API request in bytes. Images and packages have no limit |

`PORT_HTTPS` must be the port in `EXT_ENDPOINT`. When another proxy or a tunnel is in front of
the firewall, every visitor has the address of that proxy and shares one limit. Then set
Caddy's [`trusted_proxies`](https://caddyserver.com/docs/caddyfile/options#trusted-proxies)
in the `servers` block of `Caddyfile`, for example `trusted_proxies static private_ranges`.

## Something is blocked that should work

The answer is `403` with `blocked by the web application firewall`. Find the rule:

```bash
docker compose -f docker-compose.yaml -f docker-compose.waf.yaml logs waf | grep -oE '\[(id|data|uri) \\"[^]]*'
```

Rules `949110` and `980170` only report the total; the rule before them is the cause. Add a
narrow exception to `harbor-crs.conf`, restart the `waf` service and run `test.sh`. To keep
working meanwhile, set `WAF_MODE=DetectionOnly`.

## What it does not do

- Uploaded images and packages are not inspected. Use the vulnerability scanner for those.
- It does not replace updates, strong passwords or a private project setting.
- One host cannot stop a distributed flood. That needs a service in front of it.
- After too many sign-in attempts, the sign-in page still says "Invalid user name or password",
  also for the right password. Wait a minute and try again.
- It limits attackers but does not ban them. For bans or country blocking use BunkerWeb.

## Other options

- **Cloudflare in front**, for a host without a public address or to absorb floods. Cloudflare
  [limits one upload](https://developers.cloudflare.com/workers/platform/limits/) to 100 MB on
  Free and Pro and 200 MB on Business, so pushing a larger image layer will likely fail, and its
  [terms](https://www.cloudflare.com/service-specific-terms-application-services/) restrict
  serving large files on those plans. Not tested with Harbor.
- **[SWAG](../swag/README.md)**: nginx, automatic certificates and fail2ban in one container, if
  you do not need a WAF.

## BunkerWeb

```bash
# .env
WAF_DOMAIN=registry.example.com
WAF_EMAIL=you@example.com

docker compose -f docker-compose.yaml -f docker-compose.bunkerweb.yaml up -d --remove-orphans
```

| Variable | Default | Meaning |
|---|---|---|
| `WAF_DOMAIN` | `registry.example.com` | Host name in `EXT_ENDPOINT`, without port |
| `WAF_LETS_ENCRYPT`, `WAF_EMAIL` | `yes`, empty | Automatic certificate |
| `WAF_SELF_SIGNED` | `no` | `yes` together with `WAF_LETS_ENCRYPT=no` for a test |
| `WAF_RATE`, `WAF_LOGIN_RATE` | `200r/s`, `10r/m` | Requests and sign-in attempts per address |
| `WAF_BAN` | `yes` | Ban an address for an hour after 20 blocked requests in a minute |
| `WAF_BLOCK_COUNTRIES` | empty | Countries that may not connect, for example `CN RU` |
| `WAF_BUNKERNET` | `no` | Share attacker addresses with the BunkerWeb project |
| `WAF_MODE` | `On` | `DetectionOnly` logs attacks and lets them through |
| `WAF_SUBNET` | `10.213.52.0/24` | Internal network, change it when it is taken |

Remove a ban:

```bash
docker compose -f docker-compose.yaml -f docker-compose.bunkerweb.yaml exec bunkerweb bwcli unban 203.0.113.7
```

`test.sh` reports one failure here, `attack in an upload URL`. That is the gap in the table above.
