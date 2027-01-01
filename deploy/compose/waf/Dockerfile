# Caddy with the Coraza WAF engine, the OWASP Core Rule Set (part of coraza-caddy) and
# rate limiting. All parts are Apache-2.0. After a version change run test.sh.
FROM docker.io/library/caddy:2.11.9-builder AS build
# Registers coraza-wasilibs: inspects long text about 5 times faster than plain Coraza
COPY fastrx /src/fastrx
RUN xcaddy build v2.11.9 \
    --with github.com/corazawaf/coraza-caddy/v2@v2.7.1 \
    --with github.com/mholt/caddy-ratelimit@v0.1.0 \
    --with harbor.local/fastrx=/src/fastrx

FROM docker.io/library/caddy:2.11.9
COPY --from=build /usr/bin/caddy /usr/bin/caddy
