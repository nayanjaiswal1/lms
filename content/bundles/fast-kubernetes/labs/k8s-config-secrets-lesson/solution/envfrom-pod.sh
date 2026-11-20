cat > envpod.yaml <<'Y'
apiVersion: v1
kind: Pod
metadata:
  name: envpod
spec:
  containers:
  - name: app
    image: nginx:1.27
    envFrom:
    - configMapRef:
        name: myconfigmap2
Y
kubectl apply -f envpod.yaml
