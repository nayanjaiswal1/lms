In the namespace `qos`, create three pods, each with one container (image `nginx:1.27`):

- `guaranteed`: requests and limits are set for CPU (`250m`) and memory (`128Mi`) and are equal
- `burstable`: requests CPU `100m` and memory `64Mi`, with a memory limit of `256Mi` and no CPU limit
- `besteffort`: no requests and no limits at all

Kubernetes decides the QoS class itself from what you wrote. Check it with `kubectl get pod -o jsonpath='{.status.qosClass}'`.
