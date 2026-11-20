The cluster has two nodes: `kwok-node` and `node-gpu`, which is tainted `dedicated=gpu:NoSchedule`. In the namespace `ops`, create the DaemonSet `node-agent` (image `busybox:1.36`, command `sleep 3600`, pod label `app=node-agent`) so that **one pod runs on each node**, and that it replaces pods one node at a time during updates (`rollingUpdate` with `maxUnavailable: 1`).

Tolerate only that one taint: do not add a catch-all toleration.
