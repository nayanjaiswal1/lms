cd /home/labuser/work
grep -q 'configMapGenerator' overlays/prod/kustomization.yaml 2>/dev/null || { echo "overlays/prod/kustomization.yaml needs a configMapGenerator"; exit 1; }
used=$(kubectl get deploy prod-web -n d44-prod -o jsonpath='{.spec.template.spec.volumes[?(@.name=="config")].configMap.name}' 2>/dev/null)
echo "$used" | grep -Eq '^prod-app-config-[a-z0-9]{6,12}$' || { echo "the deployment must mount the generated ConfigMap (name with hash suffix), found: '$used'"; exit 1; }
data=$(kubectl get cm "$used" -n d44-prod -o jsonpath='{.data.app\.properties}' 2>/dev/null)
echo "$data" | grep -qx 'LOG_LEVEL=warn' && echo "$data" | grep -qx 'MAX_CONN=80' || { echo "the ConfigMap in use must contain LOG_LEVEL=warn and MAX_CONN=80, found: $data"; exit 1; }
n=$(kubectl get cm -n d44-prod -o name | grep -c 'configmap/prod-app-config-')
[ "$n" -ge 2 ] || { echo "found $n generated ConfigMaps; applying twice with a changed file leaves two versions"; exit 1; }
