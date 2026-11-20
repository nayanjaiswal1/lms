The app `shop` takes up to 50 seconds to start, then answers `GET /ready` (true when it can take traffic) and `GET /healthz` (true while it is not stuck) on port `8080`.

Create the Deployment `shop` in the namespace `default` with `2` replicas and one container (image `nginx:1.27`, container port `8080`) and give it three probes:

- a `startupProbe` on `/healthz` that allows the app **at least 60 seconds** to start (period times failure threshold)
- a `livenessProbe` on `/healthz` with a `failureThreshold` of at least `3`
- a `readinessProbe` on `/ready` with a `periodSeconds` of at most `10`

All three are HTTP GET probes on port `8080`. Do not use a long `initialDelaySeconds` to cover the slow start.
