Apply `broken-svc.yaml`. The `api` Service should send traffic to the backend pods, but `kubectl get endpoints api` is empty. Find the bug, fix the file, and apply it again.
