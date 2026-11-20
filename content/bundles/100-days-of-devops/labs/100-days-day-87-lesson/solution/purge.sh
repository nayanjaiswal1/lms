D=/home/labuser/work/day-87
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
cd "$D/shop"
export FILTER_BRANCH_SQUELCH_WARNING=1
git filter-branch -f --tree-filter "for f in config.py deploy.sh; do [ -f \$f ] && sed -i -E 's/AKIA[A-Z0-9]{16}/REDACTED/; s/\"[A-Za-z0-9+\\/]{40}\"/\"REDACTED\"/; s#//shop:[^@]*@#//shop:REDACTED@#; s/ghp_[A-Za-z0-9]{36}/REDACTED/' \$f; done; true" -- --all >/dev/null 2>&1
rm -rf .git/refs/original
git reflog expire --expire=now --all
git gc -q --prune=now
printf 'AWS access key id and secret access key\nDatabase password in DB_URL (postgres user shop)\nGitHub token used for deploy\n' > "$D/rotate.txt"