The group `auditors` needs to look at the cluster itself. Create:

1. a ClusterRole `cluster-reader` that allows `get`, `list` and `watch` on `nodes` and `namespaces` (core API group)
2. a ClusterRoleBinding `auditors-cluster-reader` that binds it to the **group** `auditors`

Auditors must not be able to change or delete anything, and must not read Pods or Secrets anywhere.
