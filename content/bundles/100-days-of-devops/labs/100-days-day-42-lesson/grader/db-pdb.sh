ns=d42
s=$(kubectl get pdb db-pdb -n $ns -o jsonpath='{.spec.selector.matchLabels.app} {.status.expectedPods} {.status.currentHealthy} {.status.disruptionsAllowed}' 2>/dev/null) || { echo "PodDisruptionBudget db-pdb not found"; exit 1; }
[ "$s" = "db 4 4 1" ] || { echo "db-pdb must select app=db and allow exactly 1 disruption of 4 healthy pods (selector expectedPods healthy allowed): $s"; exit 1; }
