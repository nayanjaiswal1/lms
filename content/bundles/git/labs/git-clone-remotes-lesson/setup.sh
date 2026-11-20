umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global pull.rebase false
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/srv/git /home/labuser/work/app /tmp/seed
mkdir -p /home/labuser/srv/git
git init -q --bare /home/labuser/srv/git/origin.git
git clone -q /home/labuser/srv/git/origin.git /tmp/seed 2>/dev/null
cd /tmp/seed
export GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com
c() { GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Shop" > README.md; git add -A; c 2024-01-01 "Initial commit"
echo 'echo shop' > app.sh; git add -A; c 2024-01-02 "Add app script"
echo MIT > LICENSE; git add -A; c 2024-01-03 "Add license"
git push -q origin main
git switch -q -c feature/login
echo "login form" > login.txt; git add -A; c 2024-01-04 "Add login form"
git push -q origin feature/login
cd /; rm -rf /tmp/seed
git --git-dir=/home/labuser/srv/git/origin.git symbolic-ref HEAD refs/heads/main
mkdir -p /home/labuser/bin
cat > /home/labuser/bin/teammate-push <<'SCRIPT'
#!/bin/bash
# Simulates a teammate pushing a commit to origin/main.
set -e
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
git clone -q /home/labuser/srv/git/origin.git "$t/w" 2>/dev/null; cd "$t/w"
if git log --format=%s | grep -qx "Teammate: add changelog"; then echo "teammate already pushed"; exit 0; fi
echo "# Changelog" > CHANGELOG.md; git add -A
GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com \
GIT_AUTHOR_DATE="2024-01-10T10:00:00+0000" GIT_COMMITTER_DATE="2024-01-10T10:00:00+0000" git commit -q -m "Teammate: add changelog"
git push -q origin main
echo "teammate pushed to origin/main"
SCRIPT
chmod 755 /home/labuser/bin/teammate-push
chmod -R a+rwX /home/labuser/srv/git
