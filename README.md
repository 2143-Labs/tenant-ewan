# tenant-ewan

Kubernetes manifests for the **ewan** tenant on the 2143 cloud platform. Argo CD
deploys from this repository; the platform side of the tenant lives in
[2143-Labs/cloud-argo](https://github.com/2143-Labs/cloud-argo)
(`tenants/ewan.yaml`, `docs/tenancy.md`).

## Getting access

Access follows from the Pocket ID group `tenant-ewan-admin`; nothing else is
per person. On your own machine:

1. Install [tailscale](https://tailscale.com/download) and `kubelogin`
   (`brew install int128/kubelogin/kubelogin`, `kubectl krew install oidc-login`,
   or `kubelogin-oidc` on Nix).
2. Join the platform tailnet and sign in with Pocket ID:

   ```bash
   tailscale up --login-server https://net.cloud.2143.me
   ```

   Keep tailscale's DNS on (the default): `kube.cloud.2143.me` resolves to the
   API only inside the tailnet. The tailnet reaches the Kubernetes API and
   nothing else.
3. Fetch the shared kubeconfig and sign in:

   ```bash
   curl -fsSLo ~/.kube/cloud.yaml https://raw.githubusercontent.com/2143-Labs/cloud-argo/main/docs/kubeconfig.yaml
   export KUBECONFIG=~/.kube/cloud.yaml
   kubectl get ns          # opens a browser for Pocket ID; rerun if it times out
   kubectl config set-context --current --namespace t-ewan-web
   kubectl auth whoami     # group oidc:tenant-ewan-admin
   ```

4. Web UIs, both through Pocket ID:
   - Argo CD: <https://argo.cloud.2143.me>, project `ewan`.
   - OpenBao: <https://bao.cloud.2143.me/ui/>, namespace `t-ewan`, method OIDC,
     role `tenant`.

## What you have

|Thing|Value|
|---|---|
|Namespaces|`t-ewan-web`, plus any you create: `kubectl create ns t-ewan-<name>` (lowercase), up to 5 in total. `kubectl delete ns` removes one and everything in it.|
|Quota, across all your namespaces|requests 1 CPU / 2Gi, limits 3 CPU / 3Gi, 15 pods, 10Gi storage in 4 PVCs, 10 Services|
|Per pod|at most 2 CPU / 2Gi; containers without resources get 50m / 64Mi requests and 250m / 256Mi limits; 250 Mbit/s in and out|
|Argo CD Applications|namespace `t-ewan-argo`, project `ewan`|
|Public hostnames|`*.ewan.cloud.2143.me` (Gateway `t-ewan` in namespace `traefik`, wildcard certificate already issued)|
|Secrets|OpenBao namespace `t-ewan`, KV mount `kv`; read them with an ExternalSecret against the SecretStore `openbao`, which exists in every namespace you create|
|Storage|StorageClass `local-path`: a directory on one node, not replicated, and deleted with its namespace. Back up anything you cannot lose. CloudNativePG is not available in tenant namespaces yet.|

Every pod runs under gVisor with Pod Security `restricted`: each container must
set `runAsNonRoot: true`, `allowPrivilegeEscalation: false`,
`capabilities: {drop: [ALL]}` and `seccompProfile: {type: RuntimeDefault}`
(pod or container level), or the pod is refused. Pods can
reach the internet and each other, not the Kubernetes API, the nodes or other
tenants. Services are ClusterIP only; expose things through an HTTPRoute.

The platform owns the baseline objects in each namespace (the default-deny and
allow NetworkPolicies, the LimitRange, the `eso` ServiceAccount, the
`openbao` SecretStore and the `openbao-ca` ConfigMap): you can read them, not
change them. You also cannot create NetworkPolicies, cert-manager objects,
EndpointSlices or SecretStores.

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

Argo syncs as your tenant's deployer account, with the same rights you have in
your namespaces. It cannot create Roles, RoleBindings, NetworkPolicies,
ResourceQuotas or LimitRanges; create Roles and RoleBindings with `kubectl`
instead. Create a namespace with `kubectl create ns` before an Application
targets it.

Route a hostname to a Service with an HTTPRoute:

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

Read a secret you stored in OpenBao at `kv/app` (keys `password`, ...):

```yaml
apiVersion: external-secrets.io/v1
kind: ExternalSecret
metadata:
  name: app
  namespace: t-ewan-web
spec:
  refreshInterval: 1h
  secretStoreRef: {kind: SecretStore, name: openbao}
  target: {name: app}
  dataFrom:
    - extract: {key: app}
```

This repository is public: never commit secrets here, put them in OpenBao.
