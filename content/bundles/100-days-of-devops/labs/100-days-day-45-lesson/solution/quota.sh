kubectl apply -f - <<'EOF'
apiVersion: v1
kind: ResourceQuota
metadata: {name: pods-quota, namespace: d45-batch}
spec:
  hard: {pods: "6"}
EOF
