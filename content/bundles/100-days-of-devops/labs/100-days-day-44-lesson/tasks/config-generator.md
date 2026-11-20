The base Deployment mounts a ConfigMap named `app-config`. Generate it in the prod overlay from a file instead of writing a manifest:

1. Create `overlays/prod/app.properties` with the two lines `LOG_LEVEL=warn` and `MAX_CONN=50`, add a `configMapGenerator` named `app-config` that reads it, and apply the overlay.
2. Change `MAX_CONN` to `80` in the file and apply again.

The Deployment must end up using the newest generated ConfigMap (the name has a hash suffix), and the two generated versions must both exist.
