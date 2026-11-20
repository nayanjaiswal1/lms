D=/home/labuser/work/day-28/env
cat > $D/compose.yaml <<'EOT'
services:
  web:
    image: nginx:${NGINX_TAG:?set NGINX_TAG in .env}
    environment:
      DB_HOST: ${DB_HOST:-db}
EOT
echo "NGINX_TAG=1.27-alpine" > $D/.env
