cd /home/labuser/work
cat > db-pdb.yaml <<'EOF'
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: db-pdb
  namespace: d42
spec:
  minAvailable: 3
  selector:
    matchLabels: {app: db}
EOF
kubectl apply -f db-pdb.yaml
