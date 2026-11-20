cd /home/labuser/work
helm lint inventory >/dev/null 2>&1 || { echo "helm lint inventory still reports errors"; exit 1; }
helm status inventory -n d43 >/dev/null 2>&1 || { echo "release inventory is not installed in namespace d43"; exit 1; }
[ "$(helm get values inventory -n d43 -o yaml 2>/dev/null)" = "null" ] || { echo "the release uses --set or -f overrides: fix the chart instead"; exit 1; }
d=$(kubectl get deploy inventory -n d43 -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}' 2>/dev/null)
[ "$d" = "2 nginx:1.27" ] || { echo "deployment inventory must have 2 replicas and image nginx:1.27, found: $d"; exit 1; }
e=$(kubectl get endpoints inventory -n d43 -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null)
[ -n "$e" ] || { echo "service inventory has no endpoints: does its selector match the pod labels?"; exit 1; }
