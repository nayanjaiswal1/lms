if [ "$(kubectl -n storage get pvc restored -o jsonpath='{.spec.volumeName}' 2>/dev/null)" != pv-keep ]; then
  kubectl -n storage delete pvc restored --ignore-not-found >/dev/null
  kubectl -n storage delete pvc archive-claim --ignore-not-found --wait=true >/dev/null
  for i in $(seq 1 15); do [ "$(kubectl get pv pv-keep -o jsonpath='{.status.phase}')" = Released ] && break; sleep 1; done
  kubectl patch pv pv-keep --type json -p '[{"op":"remove","path":"/spec/claimRef"}]' >/dev/null
  kubectl apply -n storage -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: restored}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: archive
  resources: {requests: {storage: 1Gi}}
EOF
  for i in $(seq 1 15); do [ "$(kubectl -n storage get pvc restored -o jsonpath='{.status.phase}')" = Bound ] && break; sleep 1; done
fi