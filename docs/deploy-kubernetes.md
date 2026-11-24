# Deploy: Kubernetes (Helm)

Files: `k8s/chart/mindforge`, `k8s/secrets.env.example`, `scripts/build-push-k8s-images.sh`, `scripts/deploy-k8s.sh`. Related: [public-domain.md](public-domain.md), [rebuild-from-scratch.md](rebuild-from-scratch.md).

`k8s/` deploys the same stack to a cluster (domain setup: [docs/public-domain.md](public-domain.md); full rebuild: [docs/rebuild-from-scratch.md](rebuild-from-scratch.md)). Lab sandboxes run as Pods (`LABS_RUNTIME=kubernetes`, default `docker`). Local test: [docs/local-k3s-dev.md](local-k3s-dev.md).

Needs: Gateway API + implementation (e.g. Traefik), cert-manager with Gateway API and a `letsencrypt-prod` ClusterIssuer, a registry, a domain, `kubectl`, `helm`.

```bash
cp k8s/secrets.env.example k8s/secrets.prod.env   # fill in
# set domain in k8s/chart/mindforge/values-prod.yaml (or pass DOMAIN=...)
REGISTRY=ghcr.io/youruser bash scripts/build-push-k8s-images.sh
IMAGE_REGISTRY=ghcr.io/youruser IMAGE_TAG=<tag printed above> bash scripts/deploy-k8s.sh prod
```

Limitations:
- Under k8s, lab `setup_script` runs as the image's default user, not root.
- Piston needs a privileged Pod. If forbidden (GKE Autopilot etc.), set `piston.enabled: false` in the values file and set `config.PISTON_URL` to an external instance.
- Postgres/Redis/MinIO run in-cluster as StatefulSets. Swap for managed services via `DATABASE_URL` / `REDIS_URL` / `MINIO_*`.
- Lab pod egress is not restricted beyond `k8s/base/networkpolicy-labs.yaml`.
