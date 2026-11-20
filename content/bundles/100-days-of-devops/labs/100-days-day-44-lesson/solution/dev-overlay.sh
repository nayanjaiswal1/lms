cd /home/labuser/work
cat > overlays/dev/kustomization.yaml <<'EOF'
resources:
- ../../base
namespace: d44-dev
namePrefix: dev-
replicas:
- {name: web, count: 1}
labels:
- pairs: {env: dev}
EOF
kubectl apply -k overlays/dev >/dev/null
