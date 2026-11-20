In namespace `d45` the Deployments `report` and `worker` each want 2 replicas, but their pods are stuck. Find the reason for each with `kubectl get pods`, `kubectl describe pod` and the events, and fix both:

- `report`: the scheduler has no node that satisfies the pod
- `worker`: the pod asks for more than any node has

Keep both Deployments and both replica counts. `worker` must keep a CPU request (a sensible one, 4 cores or less). Both must end with 2 Running pods.
