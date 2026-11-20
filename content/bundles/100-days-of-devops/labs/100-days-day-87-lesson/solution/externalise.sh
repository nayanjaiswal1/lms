D=/home/labuser/work/day-87
cd "$D/shop"
# rebuild from the pristine history so reruns are deterministic
rm -rf .git && cp -a "$D/.orig/shop/.git" .git && git checkout -q -f main
cat > config.py <<'EOT'
import os

AWS_ACCESS_KEY_ID = os.environ["AWS_ACCESS_KEY_ID"]
AWS_SECRET_ACCESS_KEY = os.environ["AWS_SECRET_ACCESS_KEY"]
DB_URL = os.environ["DB_URL"]
EOT
cat > deploy.sh <<'EOT'
#!/bin/sh
git clone "https://x-access-token:${GIT_TOKEN}@github.com/acme/shop.git"
EOT
printf 'AWS_ACCESS_KEY_ID=\nAWS_SECRET_ACCESS_KEY=\nDB_URL=\nGIT_TOKEN=\n' > .env.example
printf '.env\n' > .gitignore
git add -A && git commit -qm "read secrets from the environment"
