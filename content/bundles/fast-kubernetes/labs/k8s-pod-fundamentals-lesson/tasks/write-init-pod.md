Write your own manifest `initpod.yaml` for a pod named `initpod` that has:
- an init container named `setup` using image `busybox:1.36` with command `["sh", "-c", "echo preparing"]`
- an app container named `app` using image `nginx:1.27`

Apply it. Tip: start from `kubectl run initpod --image=nginx:1.27 --dry-run=client -o yaml > initpod.yaml` and add the `initContainers` list under `spec`.
