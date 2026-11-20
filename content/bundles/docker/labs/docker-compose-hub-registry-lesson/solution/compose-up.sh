mkdir -p /home/labuser/work-compose && cd /home/labuser/work-compose
cat > compose.yaml <<'EOF'
services:
  web:
    image: nginx:1.27-alpine
    network_mode: host
    volumes:
      - webdata:/usr/share/nginx/html
volumes:
  webdata:
EOF
docker compose up -d
