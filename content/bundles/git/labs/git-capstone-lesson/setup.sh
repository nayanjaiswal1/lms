umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global pull.rebase false
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/srv/git /home/labuser/work/storefront /tmp/seed
mkdir -p /home/labuser/srv/git
git init -q --bare /home/labuser/srv/git/storefront.git
git clone -q /home/labuser/srv/git/storefront.git /tmp/seed 2>/dev/null
cd /tmp/seed
export GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com
c() { git add -A; GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Storefront" > README.md; c 2024-07-01 "Initial commit"
printf 'GREETING="Welcome"\nround() { echo $(( ($1 + 5) / 10 * 10 )); }\n' > app.sh; c 2024-07-02 "Add app script"
printf '. ./app.sh\n[ "$(round 14)" = 10 ] || { echo FAIL; exit 1; }\necho OK\n' > check.sh; c 2024-07-03 "Add check script"
git push -q origin main
cd /; rm -rf /tmp/seed
git --git-dir=/home/labuser/srv/git/storefront.git symbolic-ref HEAD refs/heads/main
mkdir -p /home/labuser/bin
cat > /home/labuser/bin/teammate <<'SCRIPT'
#!/bin/bash
# Simulates Maya pushing to origin/main. usage: teammate land-greeting | land-bad
set -e
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
git clone -q /home/labuser/srv/git/storefront.git "$t/w" 2>/dev/null; cd "$t/w"
case "$1" in
  land-greeting) subject="Change greeting wording"; date=2024-07-10
    edit() { sed -i 's/^GREETING=.*/GREETING="Hello, welcome"/' app.sh; } ;;
  land-bad) subject="Switch to experimental rounding"; date=2024-07-20
    edit() { sed -i 's/(\$1 + 5)/($1 + 9)/' app.sh; } ;;
  *) echo "usage: teammate land-greeting | land-bad" >&2; exit 2 ;;
esac
if git log --format=%s | grep -qx "$subject"; then echo "already landed: $subject"; exit 0; fi
edit; git add -A
GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com \
GIT_AUTHOR_DATE="${date}T10:00:00+0000" GIT_COMMITTER_DATE="${date}T10:00:00+0000" git commit -q -m "$subject"
git push -q origin main
echo "pushed to origin/main: $subject"
SCRIPT
chmod 755 /home/labuser/bin/teammate
chmod -R a+rwX /home/labuser/srv/git
