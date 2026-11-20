cd /home/labuser/work
k=overlays/dev/kustomization.yaml
[ -f $k ] && grep -q '\.\./\.\./base' $k || { echo "overlays/dev/kustomization.yaml must list ../../base under resources"; exit 1; }
grep -Eq 'kind: *(Deployment|Service)' $k && { echo "the overlay must not copy the base manifests"; exit 1; }
d=$(kubectl get deploy dev-web -n d44-dev -o jsonpath='{.spec.replicas} {.metadata.labels.env} {.spec.selector.matchLabels.app}' 2>/dev/null) || { echo "deployment dev-web not found in namespace d44-dev"; exit 1; }
[ "$d" = "1 dev web" ] || { echo "dev-web must have 1 replica, label env=dev and keep the selector app=web, found: $d"; exit 1; }
kubectl get svc dev-web -n d44-dev -o jsonpath='{.metadata.labels.env}' 2>/dev/null | grep -qx dev || { echo "service dev-web with label env=dev not found"; exit 1; }
