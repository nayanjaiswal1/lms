The namespace `team-a` is shared by one team. In it, create:

1. a ResourceQuota `compute` allowing at most `4` pods, `1` CPU of total requests (`requests.cpu`), `2` CPUs of total limits (`limits.cpu`) and `1Gi` of total memory requests (`requests.memory`)
2. a LimitRange `defaults` that gives every container without its own settings a default request of CPU `100m` and memory `128Mi` and a default limit of CPU `500m` and memory `256Mi`
3. a pod `plain` (image `nginx:1.27`) that sets **no** resources in its manifest

Create the quota first and try the pod before the LimitRange exists to see what the quota does to a pod without requests.
