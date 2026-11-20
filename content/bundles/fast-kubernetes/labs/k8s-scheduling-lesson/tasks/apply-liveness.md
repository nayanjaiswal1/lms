Apply `liveness.yaml`. Use `kubectl describe pod liveness-http`, `liveness-exec` and `goproxy` and find the `Liveness:` line for each: HTTP, exec and TCP.

On a real cluster, `liveness-exec` deletes its health file after 30 seconds, so its RESTARTS counter starts climbing. Simulated nodes do not run probes, so here you only inspect the configuration.
