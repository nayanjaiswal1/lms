kubectl label namespace team-a pod-security.kubernetes.io/enforce=restricted
kubectl run root-pod --image=nginx:1.27 -n team-a || true
