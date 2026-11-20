kubectl delete pod shared --ignore-not-found --now >/dev/null
kubectl apply -f - <<'YAML'
apiVersion: v1
kind: Pod
metadata: {name: shared}
spec:
  volumes:
  - name: workdir
    emptyDir: {}
  initContainers:
  - name: prep
    image: busybox:1.36
    command: ["sh", "-c", "echo ready > /work/ready"]
    volumeMounts: [{name: workdir, mountPath: /work}]
  containers:
  - name: app
    image: nginx:1.27
    volumeMounts: [{name: workdir, mountPath: /work}]
  - name: logger
    image: busybox:1.36
    command: ["sleep", "3600"]
    volumeMounts: [{name: workdir, mountPath: /work}]
YAML