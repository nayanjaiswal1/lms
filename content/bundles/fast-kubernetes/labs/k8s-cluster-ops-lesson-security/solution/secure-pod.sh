cat > /home/labuser/work/safe-pod.yaml <<'Y'
apiVersion: v1
kind: Pod
metadata:
  name: safe-pod
  namespace: team-a
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 101
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: web
    image: nginxinc/nginx-unprivileged:1.27
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop: ["ALL"]
Y
kubectl apply -f /home/labuser/work/safe-pod.yaml