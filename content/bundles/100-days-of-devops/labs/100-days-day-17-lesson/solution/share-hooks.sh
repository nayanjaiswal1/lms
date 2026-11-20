cd /home/labuser/work/day-17/svc
mkdir -p .githooks
cp .git/hooks/pre-commit .git/hooks/commit-msg .githooks/
chmod +x .githooks/pre-commit .githooks/commit-msg
git config --local core.hooksPath .githooks
git add .githooks
git diff --cached --quiet || git commit -q -m "chore: share git hooks"