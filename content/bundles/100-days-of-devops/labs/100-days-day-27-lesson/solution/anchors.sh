cd /home/labuser/work/day-27/anchors
docker compose down -t 0 >/dev/null 2>&1 || true
cat > compose.yaml <<'EOT'
x-common: &common
  restart: unless-stopped
  logging:
    driver: json-file
    options:
      max-size: "10m"
      max-file: "3"

services:
  web:
    <<: *common
    image: nginx:1.27-alpine
  api:
    <<: *common
    image: busybox:1.36
    command: ["sleep", "3600"]
  worker:
    <<: *common
    image: busybox:1.36
    command: ["sleep", "3600"]
EOT