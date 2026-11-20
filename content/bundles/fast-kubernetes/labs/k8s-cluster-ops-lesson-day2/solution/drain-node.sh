kubectl drain node2 --ignore-daemonsets --delete-emptydir-data --timeout=60s
kubectl rollout status deployment/web --timeout=60s
