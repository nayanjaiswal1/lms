Label the namespace `team-a` with `pod-security.kubernetes.io/enforce=restricted`. Then try `kubectl run root-pod --image=nginx:1.27 -n team-a` and read the error. The pod is rejected.
