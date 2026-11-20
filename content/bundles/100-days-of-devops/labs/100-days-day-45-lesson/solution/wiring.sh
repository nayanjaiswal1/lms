kubectl patch svc web -n d45 -p '{"spec":{"selector":{"app":"web"}}}'
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata: {name: data-pv}
spec:
  capacity: {storage: 5Gi}
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  hostPath: {path: /tmp/data-pv}
EOF
