ns=d42
g() { kubectl get hpa.v2.autoscaling shop -n $ns -o jsonpath="$1" 2>/dev/null; }
[ "$(g '{.spec.minReplicas}-{.spec.maxReplicas}')" = "2-10" ] || { echo "keep min 2 and max 10 on the shop autoscaler"; exit 1; }
[ "$(g '{.spec.behavior.scaleDown.stabilizationWindowSeconds}')" = 300 ] || { echo "scaleDown.stabilizationWindowSeconds must be 300"; exit 1; }
g '{range .spec.behavior.scaleDown.policies[*]}{.type}={.value}/{.periodSeconds}{"\n"}{end}' | grep -Fxq 'Percent=50/60' || { echo "scaleDown needs a policy Percent 50 per 60 seconds"; exit 1; }
g '{range .spec.behavior.scaleUp.policies[*]}{.type}={.value}/{.periodSeconds}{"\n"}{end}' | grep -Fxq 'Pods=4/60' || { echo "scaleUp needs a policy Pods 4 per 60 seconds"; exit 1; }
