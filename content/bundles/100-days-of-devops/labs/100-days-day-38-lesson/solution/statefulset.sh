[ "$(kubectl -n stateful get service db -o jsonpath='{.spec.clusterIP}' 2>/dev/null)" = None ] || kubectl -n stateful delete service db --ignore-not-found >/dev/null
kubectl -n stateful delete deployment db --ignore-not-found >/dev/null
kubectl apply -n stateful -f - <<'EOF'
apiVersion: v1
kind: Service
metadata: {name: db}
spec:
  clusterIP: None
  selector: {app: db}
  ports: [{port: 5432}]
---
apiVersion: apps/v1
kind: StatefulSet
metadata: {name: db}
spec:
  serviceName: db
  replicas: 3
  selector: {matchLabels: {app: db}}
  template:
    metadata: {labels: {app: db}}
    spec:
      containers:
      - name: db
        image: postgres:16
        volumeMounts: [{name: data, mountPath: /var/lib/postgresql/data}]
  volumeClaimTemplates:
  - metadata: {name: data}
    spec:
      accessModes: [ReadWriteOnce]
      storageClassName: manual
      resources: {requests: {storage: 1Gi}}
EOF
for i in $(seq 1 30); do [ "$(kubectl -n stateful get pods --no-headers 2>/dev/null | grep -c ' Running ')" = 3 ] && break; sleep 1; done
