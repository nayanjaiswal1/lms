ns=d42
req=$(kubectl get deploy shop -n $ns -o jsonpath='{.spec.template.spec.containers[0].resources.requests.cpu}' 2>/dev/null)
[ -n "$req" ] || { echo "the shop container has no cpu request: utilization needs one"; exit 1; }
h=$(kubectl get hpa.v2.autoscaling shop -n $ns -o jsonpath='{.spec.scaleTargetRef.kind}/{.spec.scaleTargetRef.name} {.spec.minReplicas}-{.spec.maxReplicas} {range .spec.metrics[*]}{.type}:{.resource.name}:{.resource.target.type}:{.resource.target.averageUtilization};{end}' 2>/dev/null) || { echo "HorizontalPodAutoscaler shop not found"; exit 1; }
[ "$h" = "Deployment/shop 2-10 Resource:cpu:Utilization:60;" ] || { echo "hpa must target Deployment/shop, 2 to 10 replicas, cpu Utilization 60; found: $h"; exit 1; }
