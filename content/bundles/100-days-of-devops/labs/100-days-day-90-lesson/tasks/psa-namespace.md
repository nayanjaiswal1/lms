Pod Security Admission is built into Kubernetes and configured with namespace labels. Write `k8s/namespace.yaml` with a single Namespace `payments` that:

- **enforces** the `restricted` level, pinned to version `v1.31`
- **audits** and **warns** at the `restricted` level too
