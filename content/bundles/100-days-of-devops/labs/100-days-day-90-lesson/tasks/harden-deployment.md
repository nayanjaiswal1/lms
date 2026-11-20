`/home/labuser/work/day-90/k8s/deployment.yaml` is a payment API that runs with far too many privileges. Edit it so that every container, including the init container, meets the Kubernetes **restricted** Pod Security Standard:

- not privileged, `allowPrivilegeEscalation: false`
- `runAsNonRoot: true` and not user 0
- `seccompProfile` of type `RuntimeDefault`
- drop `ALL` capabilities (adding back only `NET_BIND_SERVICE` is allowed)
- `readOnlyRootFilesystem: true`
- no `hostNetwork`, `hostPID`, `hostIPC`, `hostPath` volumes or `hostPort`

Keep the name, namespace, replicas, selector, images, container port and init container. The app writes temporary files to `/tmp`, so mount an `emptyDir` volume there. There is no cluster in this lab: the check validates the schema with kubeconform and evaluates a policy that encodes the standard.
