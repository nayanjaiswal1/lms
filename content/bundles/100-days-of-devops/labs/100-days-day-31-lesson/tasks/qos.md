Create two pods with the image `nginx:1.27`:

- `guard`: requests and limits both `cpu: 250m` and `memory: 128Mi`
- `burst`: requests `cpu: 100m`, limit `cpu: 500m`, no memory settings

Then run `kubectl get pod guard burst -o custom-columns=NAME:.metadata.name,QOS:.status.qosClass` and read the classes Kubernetes assigned.
