kubectl delete pvc orders-data -n shop
cat > /home/labuser/work/orders-pvc.yaml <<'Y'
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: orders-data
  namespace: shop
spec:
  storageClassName: ""
  accessModes: ["ReadWriteOnce"]
  resources:
    requests:
      storage: 10Gi
Y
kubectl apply -f /home/labuser/work/orders-pvc.yaml