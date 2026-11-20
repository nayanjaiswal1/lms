kubectl apply -f bigclaim.yaml
cat > bigpv.yaml <<'Y'
apiVersion: v1
kind: PersistentVolume
metadata:
  name: bigpv
spec:
  capacity:
    storage: 50Gi
  accessModes:
  - ReadWriteMany
  hostPath:
    path: /data/big
Y
kubectl apply -f bigpv.yaml
