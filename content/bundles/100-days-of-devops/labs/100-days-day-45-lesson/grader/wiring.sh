ns=d45
sel=$(kubectl get svc web -n $ns -o jsonpath='{.spec.selector.app}' 2>/dev/null)
[ "$sel" = web ] || { echo "service web selects app=$sel, which no pod has"; exit 1; }
n=$(kubectl get endpoints web -n $ns -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null | wc -w)
[ "$n" = 2 ] || { echo "service web should have 2 endpoints, has $n"; exit 1; }
p=$(kubectl get pvc data -n $ns -o jsonpath='{.status.phase} {.spec.resources.requests.storage} {.spec.storageClassName}' 2>/dev/null)
[ "$p" = "Bound 5Gi manual" ] || { echo "pvc data must be Bound (5Gi, class manual), found: $p"; exit 1; }
