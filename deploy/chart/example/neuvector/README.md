# NeuVector scanner

Registers a [NeuVector](https://github.com/neuvector/registry-adapter)
registry adapter as an additional scanner and makes it the default. Trivy
stays on for SBOMs. [`values.yaml`](values.yaml) carries the configuration;
the [NeuVector guide](../../docs/guide/neuvector.md) explains it.

## Deploy

NeuVector runs in its own namespace with the adapter enabled. Harbor only
needs the credentials Harbor uses to call the adapter. Both Secrets must hold
the same `username` and `password`: the adapter accepts the pair in
`nv-adapter-auth`, and Harbor sends the pair in `neuvector-adapter-auth`.

```bash
kubectl create namespace neuvector
kubectl -n neuvector create secret generic nv-adapter-auth \
  --from-literal=username=harbor --from-literal=password='CHANGE_ME'
helm install neuvector neuvector/core -n neuvector \
  --set cve.adapter.enabled=true \
  --set cve.adapter.harbor.protocol=https \
  --set cve.adapter.harbor.secretName=nv-adapter-auth

kubectl create namespace harbor
kubectl -n harbor create secret generic neuvector-adapter-auth \
  --from-literal=username=harbor --from-literal=password='CHANGE_ME'
kubectl -n harbor create secret generic harbor-admin \
  --from-literal=HARBOR_ADMIN_PASSWORD='CHANGE_ME_ADMIN'
helm install harbor . -n harbor -f example/neuvector/values.yaml
```

Core logs `Successfully registered NeuVector scanner` on start. The values
file also expects a database Secret `harbor-database`; adjust `database` to
your setup.
