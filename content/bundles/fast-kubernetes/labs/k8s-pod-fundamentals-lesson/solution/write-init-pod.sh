cat > initpod.yaml <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: initpod
spec:
  initContainers:
  - name: setup
    image: busybox:1.36
    command: ["sh", "-c", "echo preparing"]
  containers:
  - name: app
    image: nginx:1.27
EOF
kubectl apply -f initpod.yaml
