cd /home/labuser/work
grep -q configMapGenerator overlays/prod/kustomization.yaml || cat >> overlays/prod/kustomization.yaml <<'EOF'
configMapGenerator:
- name: app-config
  files:
  - app.properties
EOF
printf 'LOG_LEVEL=warn\nMAX_CONN=50\n' > overlays/prod/app.properties
kubectl apply -k overlays/prod >/dev/null
printf 'LOG_LEVEL=warn\nMAX_CONN=80\n' > overlays/prod/app.properties
kubectl apply -k overlays/prod >/dev/null