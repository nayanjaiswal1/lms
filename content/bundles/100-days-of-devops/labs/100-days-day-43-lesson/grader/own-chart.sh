cd /home/labuser/work
grep -q '^name: shop$' shop/Chart.yaml 2>/dev/null || { echo "chart directory shop with Chart.yaml name: shop not found (use helm create shop)"; exit 1; }
grep -q 'replicaCount' prod-values.yaml 2>/dev/null && grep -q '8080' prod-values.yaml || { echo "prod-values.yaml with your overrides not found"; exit 1; }
helm status shop -n d43 >/dev/null 2>&1 || { echo "release shop is not installed in namespace d43"; exit 1; }
v=$(helm get values shop -n d43 -o yaml 2>/dev/null)
echo "$v" | grep -Eq '^replicaCount: 3$' || { echo "release shop was not installed with replicaCount 3 from a values file (helm get values shop -n d43)"; exit 1; }
d=$(kubectl get deploy shop -n d43 -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}' 2>/dev/null)
[ "$d" = "3 nginx:1.27" ] || { echo "deployment shop must have 3 replicas and image nginx:1.27, found: $d"; exit 1; }
p=$(kubectl get svc shop -n d43 -o jsonpath='{.spec.ports[0].port}' 2>/dev/null)
[ "$p" = 8080 ] || { echo "service shop must listen on 8080, found: $p"; exit 1; }
grep -Eq '^replicaCount: 1$' shop/values.yaml || { echo "leave the chart defaults alone: environment settings belong in prod-values.yaml"; exit 1; }
