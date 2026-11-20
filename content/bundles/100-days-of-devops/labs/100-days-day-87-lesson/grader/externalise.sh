D=/home/labuser/work/day-87
cd "$D/shop" || exit 1
[ -z "$(git status --porcelain)" ] || { echo "commit your changes (git status is not clean)"; exit 1; }
[ "$(git rev-list --count HEAD)" -ge 5 ] || { echo "make a new commit with the change"; exit 1; }
gitleaks detect --source . --no-git --no-banner >/dev/null 2>&1 || { echo "gitleaks still finds a secret in the working tree:"; gitleaks detect --source . --no-git --no-banner --report-format json --report-path /dev/stdout 2>/dev/null | python3 -c "import sys,json;[print(' ',f['File'],f['RuleID']) for f in json.load(sys.stdin)]"; exit 1; }
git grep -qE 'hunter2|wJk8Zq3Lp0' HEAD && { echo "a database password or key is still in the files"; exit 1; }
for v in AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY DB_URL GIT_TOKEN; do
  grep -q "$v" .env.example 2>/dev/null || { echo ".env.example must list $v"; exit 1; }
done
grep -qxE '\.env' .gitignore 2>/dev/null || { echo ".gitignore must ignore .env"; exit 1; }
grep -qE '^(AWS_SECRET_ACCESS_KEY|DB_URL|GIT_TOKEN)=.{12,}' .env.example && { echo ".env.example must hold placeholders, not values"; exit 1; }
out=$(AWS_ACCESS_KEY_ID=idX AWS_SECRET_ACCESS_KEY=secY DB_URL=dbZ python3 -c 'import config; print(config.AWS_ACCESS_KEY_ID, config.AWS_SECRET_ACCESS_KEY, config.DB_URL)' 2>&1)
[ "$out" = "idX secY dbZ" ] || { echo "config.py must read the three values from environment variables (got: $out)"; exit 1; }
grep -q 'GIT_TOKEN' deploy.sh || { echo "deploy.sh must take the token from \$GIT_TOKEN"; exit 1; }
