cat > hungry.yaml <<'Y'
apiVersion: v1
kind: Pod
metadata:
  name: hungry
spec:
  containers:
  - name: hungry
    image: nginx:1.27
    resources:
      requests:
        cpu: "64"
Y
kubectl apply -f hungry.yaml
