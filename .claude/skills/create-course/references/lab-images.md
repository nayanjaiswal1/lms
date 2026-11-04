# Special lab images

## Kubernetes: `environment: mindforge/lab-k8s:1.31`

Real control plane with kwok-simulated nodes. Objects, scheduling and controllers (Deployments,
DaemonSets, StatefulSets, Jobs, CronJobs, PV binding, PDB-aware drains, NoExecute eviction, HPA
objects) behave for real. No container process exists: no `exec`/`logs`/`port-forward`, probes never
run, images are never pulled. `helm` is installed (local charts only). Extra nodes: apply a Node
manifest annotated `kwok.x-k8s.io/node: fake`. Controller list and gaps: `docs/content-pipeline.md`
"Known Constraints When Authoring Lab Tasks". Example of every pattern: `content/courses/fast-kubernetes/**`.

## Nested Docker: `environment: mindforge/lab-docker:27`

The only image that runs a real Docker daemon inside the student's sandbox. Operator- and org-gated,
off by default; security model in `docs/labs.md` "Nested Docker labs" (`LABS_IMAGE_PROFILES` ->
"nested-docker" profile, `lab_org_config.allowed_images`, isolated `mindforge-labs-dind` network).
Everything below was learned by running the image and tasks against the real flags `container.go` emits.

- **Use `--network host` on every `docker run`/`docker build`** in a task's `description`,
  `hint_context`, `verification_script` and `solution_script` (`--network=host` for `build` whenever the
  Dockerfile has a `RUN`; add it unconditionally). Without it creation fails with
  `failed to disable IPv6 on container's interface eth0: unknown`: the rootless dockerd lives in its
  own netns, and a second netns level (any bridge, including the default) hits a rootless-in-rootless
  kernel limit with no fix short of `sysbox-runc`. Assume every task needs it.
- **The terminal can't `curl`/`wget`/`nc` a container's port, even with `--network host`.** dockerd and
  its containers live in a netns separate from the student's terminal (ttyd) and
  `verification_script`/`Exec()`; only the docker socket (a file) bridges them.
  - To check a container serves something, run a second host-networked container that does the fetch,
    e.g. `docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:PORT`. Two
    host-networked containers share a stack with each other. Every task in `content/courses/docker/`
    does this; copy it.
  - `docker build/push/pull/load/exec` typed in the terminal work fine: the daemon does them.
- **Compose:** give every service `network_mode: host`, so Compose never creates its own bridge.
  Services then can't resolve each other by name; use `127.0.0.1`.
- **User-defined bridge networks:** `docker network create` works (control plane only), but attaching
  a container fails the same way. A task can verify creating/inspecting a network
  (`docker network inspect ... --format '{{.Driver}}'`) but not name resolution between containers.
  Pattern: `content/courses/docker/networking-volumes/01-lesson.md` (creation verified live,
  "reach each other by name" is prose-only with the constraint explained).
- **Offline registry** (`localhost:5000`, started by the entrypoint with `--network host`): reachable
  via `docker push/pull/tag` directly. Only raw HTTP checks (a catalog `curl`) need the two-container pattern.
- **Base images are preloaded, never pulled** (no internet). The Dockerfile bakes `docker save`
  tarballs for `alpine:3.20`, `busybox:1.36`, `nginx:1.27-alpine`, `python:3.12-alpine`, `registry:2`,
  `docker load`'d at boot. To use another image, extend that list and rebuild.
