The `cache` Deployment (`cache.yaml`, namespace `d41`) needs fast disks. Label the nodes `node-a` and `node-c` with `disk=ssd` (and no other node).

Then make `cache` run only on nodes labelled `disk=ssd` using a **required node affinity** (`requiredDuringSchedulingIgnoredDuringExecution` with `matchExpressions`, operator `In`). A plain `nodeSelector` is not accepted this time. Apply it.
