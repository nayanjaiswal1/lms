cat > /home/labuser/work/day-28/secrets/compose.yaml <<'EOT'
services:
  db:
    image: alpine:3.20
    command: ['sh', '-c', 'test -r "$$POSTGRES_PASSWORD_FILE" && echo password file found || echo no password file; sleep 600']
    environment:
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
secrets:
  db_password:
    file: ./db_password.txt
EOT
