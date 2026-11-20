ns=d42
s=$(kubectl get pdb web-pdb -n $ns -o jsonpath='{.spec.selector.matchLabels.app} {.status.expectedPods} {.status.disruptionsAllowed}' 2>/dev/null) || { echo "PodDisruptionBudget web-pdb must still exist"; exit 1; }
set -- $s
[ "$1" = web ] && [ "$2" = 3 ] || { echo "web-pdb must still select the 3 web pods: $s"; exit 1; }
[ "${3:-0}" -ge 1 ] && [ "${3:-0}" -le 2 ] || { echo "web-pdb allows ${3:-0} disruptions; it must allow 1 or 2 (not 0, and not all 3)"; exit 1; }
