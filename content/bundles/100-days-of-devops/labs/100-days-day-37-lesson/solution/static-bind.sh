if [ "$(kubectl -n storage get pvc db-claim -o jsonpath='{.spec.volumeName}' 2>/dev/null)" != pv-data ]; then
  kubectl -n storage delete pod db --ignore-not-found --wait=false >/dev/null
  kubectl -n storage delete pvc db-claim --ignore-not-found >/dev/null
fi
kubectl apply -n storage -f - <<'EOF'
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: db-claim}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: ""
  resources: {requests: {storage: 2Gi}}
  selector: {matchLabels: {tier: db}}
---
apiVersion: v1
kind: Pod
metadata: {name: db}
spec:
  containers:
  - name: db
    image: postgres:16
    volumeMounts: [{name: data, mountPath: /var/lib/postgresql/data}]
  volumes:
  - name: data
    persistentVolumeClaim: {claimName: db-claim}
EOF
