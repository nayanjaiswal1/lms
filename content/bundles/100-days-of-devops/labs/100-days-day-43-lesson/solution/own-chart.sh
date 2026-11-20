cd /home/labuser/work
[ -d shop ] || helm create shop >/dev/null
cat > prod-values.yaml <<'EOF'
replicaCount: 3
image:
  repository: nginx
  tag: "1.27"
service:
  port: 8080
EOF
helm upgrade --install shop ./shop -n d43 -f prod-values.yaml >/dev/null
