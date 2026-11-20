cd /home/labuser/work
cat > overlays/prod/limits.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  template:
    spec:
      containers:
      - name: web
        resources:
          limits: {cpu: 500m, memory: 256Mi}
EOF
cat > overlays/prod/kustomization.yaml <<'EOF'
resources:
- ../../base
namespace: d44-prod
namePrefix: prod-
replicas:
- {name: web, count: 4}
images:
- {name: nginx, newTag: "1.27"}
patches:
- path: limits.yaml
EOF
kubectl apply -k overlays/prod >/dev/null
