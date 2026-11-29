# tenant-ewan

Kubernetes manifests for the **ewan** tenant on the 2143 cloud platform. Argo CD
deploys from this repository; the platform side of the tenant lives in
[2143-Labs/cloud-argo](https://github.com/2143-Labs/cloud-argo)
(`tenants/ewan.yaml`, `docs/tenancy.md`).

## What you have

|Thing|Value|
|---|---|
|Workload namespace|`t-ewan-web`|
|Argo CD Applications|namespace `t-ewan-argo`, project `ewan`|
|Access group (Pocket ID)|`tenant-ewan-admin`|
|Public hostnames|`*.ewan.cloud.2143.me` (Gateway `t-ewan` in namespace `traefik`, wildcard certificate already issued)|
|Secrets|OpenBao namespace `t-ewan`, KV mount `kv`; read them with an ExternalSecret against the SecretStore `openbao`|
|Storage|StorageClass `local-path`: a directory on one node, not replicated. Use application-level replication (e.g. CloudNativePG) for anything you cannot lose.|

Every pod runs under gVisor with Pod Security `restricted`. Pods can reach the
internet and each other, not the Kubernetes API, the nodes or other tenants.

## Deploying

Create an Application in `t-ewan-argo` that points at a path in this repository:

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: web
  namespace: t-ewan-argo
spec:
  project: ewan
  source:
    repoURL: https://github.com/2143-Labs/tenant-ewan.git
    targetRevision: main
    path: web
  destination:
    server: https://kubernetes.default.svc
    namespace: t-ewan-web
  syncPolicy:
    automated: {prune: true, selfHeal: true}
```

Route a hostname to a Service with an HTTPRoute in `t-ewan-web`:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: app
  namespace: t-ewan-web
spec:
  parentRefs:
    - {group: gateway.networking.k8s.io, kind: Gateway, name: t-ewan, namespace: traefik}
  hostnames: [app.ewan.cloud.2143.me]
  rules:
    - backendRefs: [{name: app, port: 80}]
```

This repository is public: never commit secrets here, put them in OpenBao.
