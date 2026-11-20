cat > /home/labuser/work/day-28/health/compose.yaml <<'EOT'
services:
  db:
    image: alpine:3.20
    command: ['sh', '-c', 'rm -f /shared/ready; sleep 7; touch /shared/ready; sleep 600']
    volumes:
      - shared:/shared
    healthcheck:
      test: ["CMD-SHELL", "test -f /shared/ready"]
      interval: 2s
      timeout: 1s
      retries: 5
      start_period: 10s
  app:
    image: alpine:3.20
    command: ['sh', '-c', 'if [ -f /shared/ready ]; then echo db-was-ready; else echo db-not-ready; fi > /shared/app-saw; sleep 600']
    volumes:
      - shared:/shared
    depends_on:
      db:
        condition: service_healthy
volumes:
  shared:
EOT