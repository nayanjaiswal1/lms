Write `/home/labuser/work/day-89/policy/images.rego` (package `main`) so that `conftest` rejects a Kubernetes manifest when any container uses an image that is neither tagged with a version nor pinned by digest. That means: no tag, the tag `latest`, in `containers` or in `initContainers`, for Deployments, StatefulSets, DaemonSets and bare Pods.

Careful with registry host ports: `localhost:5000/app` has a colon but no tag. Images like `nginx:1.27`, `registry.example.test:5000/app:v2` and `nginx@sha256:...` are fine. Try it on the examples in `manifests/`.
