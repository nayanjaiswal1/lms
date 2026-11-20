Create `overlays/prod/kustomization.yaml` for namespace `d44-prod` with the name prefix `prod-` and 4 replicas. Production also:

- uses the image tag `1.27` (set it with the `images:` transformer, do not edit the base)
- gets resource limits through a **patch** (a strategic merge patch in `overlays/prod/limits.yaml`): `cpu: 500m` and `memory: 256Mi` on the `web` container

Apply it with `kubectl apply -k overlays/prod`. The base must stay unchanged.
