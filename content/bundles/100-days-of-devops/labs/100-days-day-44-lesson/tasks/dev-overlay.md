`base/` holds a plain Deployment and Service called `web` (2 replicas, `nginx:1.25`). Do not edit the base. Create `overlays/dev/kustomization.yaml` that builds on it and changes:

- the namespace to `d44-dev`
- every name gets the prefix `dev-`
- the Deployment runs 1 replica
- every object gets the label `env: dev` (a plain label on the objects, not in the selectors)

Apply it with `kubectl apply -k overlays/dev`.
