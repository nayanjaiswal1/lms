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
- Piston needs a privileged Pod or, with `piston.sandbox: sysbox`, a node with sysbox ([labs.md](labs.md), "Piston sandbox"). If neither is possible (GKE Autopilot etc.), set `piston.enabled: false` in the values file and set `config.PISTON_URL` to an external instance.
- Postgres/Redis/MinIO run in-cluster as StatefulSets. Swap for managed services via `DATABASE_URL` / `REDIS_URL` / `MINIO_*`.
- Lab pods have no internet access; the switch for a lab that needs it is in [labs.md](labs.md), "Egress Control".

## Hardening (HPA, PDB, NetworkPolicy)

All in `templates/hardening.yaml`; values under `autoscaling`, `podDisruptionBudget`, `networkPolicy.defaultDeny`.

- Backend HPA on CPU (`autoscaling.backend.enabled`, default off; `replicas.backend` is ignored when on). Keep `maxReplicas x pool_max_conns` inside the Postgres budget ([database-scaling.md](database-scaling.md)).
- PodDisruptionBudget `minAvailable: 1` for backend and frontend, rendered only when that workload has 2+ replicas, so the single-replica ideapad can still drain its node.
- Default-deny ingress for the app namespace (`networkPolicy.defaultDeny.enabled`, default off). Allows: the namespace itself, the Gateway namespace (`kube-system`), `monitoring` (Prometheus scrape), and `extraIngressNamespaces`. Check where cloudflared runs before enabling and add its namespace there. Postgres, Redis and MinIO keep their own allow-lists; lab pods are denied (their namespace is never allowed, and their egress policy already blocks cluster ranges).
- Every workload in the chart already sets requests and limits.
