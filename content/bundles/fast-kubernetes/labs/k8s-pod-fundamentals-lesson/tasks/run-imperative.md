Create a pod called `mypod` from the image `nginx:1.27` using `kubectl run`. Then look at it with `kubectl get pods -o wide`.

Note: nodes in this sandbox are simulated. Pods really get scheduled and become `Running`, but no real process runs inside them, so `kubectl logs`, `exec` and `port-forward` will not work here.
