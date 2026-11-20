cd /home/labuser/work
k=overlays/prod/kustomization.yaml
[ -f $k ] && grep -q '\.\./\.\./base' $k || { echo "overlays/prod/kustomization.yaml must list ../../base"; exit 1; }
grep -Eq '^images:' $k || { echo "set the tag with the images: transformer"; exit 1; }
grep -Eq '^(patches|patchesStrategicMerge):' $k || { echo "add the limits through a patch"; exit 1; }
grep -q 'nginx:1.25' base/deployment.yaml && grep -q 'replicas: 2' base/deployment.yaml || { echo "the base must stay unchanged"; exit 1; }
d=$(kubectl get deploy prod-web -n d44-prod -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image} {.spec.template.spec.containers[0].resources.limits.cpu} {.spec.template.spec.containers[0].resources.limits.memory}' 2>/dev/null) || { echo "deployment prod-web not found in namespace d44-prod"; exit 1; }
[ "$d" = "4 nginx:1.27 500m 256Mi" ] || { echo "prod-web must have 4 replicas, nginx:1.27 and limits 500m/256Mi, found: $d"; exit 1; }
