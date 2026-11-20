cd /home/labuser/work/day-27/volumes
docker compose down -t 0 -v >/dev/null 2>&1 || true
cat > compose.yaml <<'EOT'
services:
  db:
    image: lab-db:1
    volumes:
      - dbdata:/var/lib/lab-db
  web:
    image: nginx:1.27-alpine
    volumes:
      - ./site:/usr/share/nginx/html:ro
      - type: tmpfs
        target: /var/cache/nginx
volumes:
  dbdata:
EOT
