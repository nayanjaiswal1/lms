Create a pod named `web` in the `default` namespace:

- one container with the image `nginx:1.27`
- labels `app=web` and `tier=frontend`
- container port `80`
- the environment variable `APP_ENV` set to `dev`

Write the manifest in `/home/labuser/work/day-31/web.yaml` and apply it, or generate it with `kubectl run ... --dry-run=client -o yaml`.
