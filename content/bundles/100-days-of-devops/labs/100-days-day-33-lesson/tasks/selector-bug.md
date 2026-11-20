The service `broken-svc` was meant to reach the `backend` pods on port 8080, but clients get connection errors. Investigate with `kubectl get endpoints broken-svc`, `kubectl describe service broken-svc` and `kubectl get pods --show-labels`, then fix the service so that it has both backend pods as endpoints.

Its port must stay `80` to `8080`.
