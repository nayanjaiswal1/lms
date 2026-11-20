kubectl delete pod cfg-pod --ignore-not-found --now >/dev/null
kubectl apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: {name: cfg-pod}
spec:
  containers:
  - name: app
    image: nginx:1.27
    env:
    - name: LOG_LEVEL
      valueFrom: {configMapKeyRef: {name: app-config, key: LOG_LEVEL}}
    - name: DB_PASSWORD
      valueFrom: {secretKeyRef: {name: db-creds, key: password}}
    volumeMounts: [{name: cfg, mountPath: /etc/app}]
  volumes:
  - name: cfg
    configMap: {name: app-config}
YAML
for i in $(seq 1 30); do [ "$(kubectl get pod cfg-pod -o jsonpath='{.status.phase}')" = Running ] && break; sleep 1; done