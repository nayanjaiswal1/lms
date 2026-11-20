umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/srv/git /home/labuser/work/onboarding /tmp/seed
mkdir -p /home/labuser/srv/git
git init -q --bare /home/labuser/srv/git/team.git
git init -q --bare /home/labuser/srv/git/backup.git
git clone -q /home/labuser/srv/git/team.git /tmp/seed 2>/dev/null
cd /tmp/seed
export GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com
echo "# Brightside Shop" > README.md; git add -A
GIT_AUTHOR_DATE="2024-01-01T10:00:00+0000" GIT_COMMITTER_DATE="2024-01-01T10:00:00+0000" git commit -q -m "Initial commit"
git push -q origin main
cd /; rm -rf /tmp/seed
git --git-dir=/home/labuser/srv/git/team.git symbolic-ref HEAD refs/heads/main
git --git-dir=/home/labuser/srv/git/backup.git symbolic-ref HEAD refs/heads/main
git clone -q /home/labuser/srv/git/team.git /home/labuser/work/onboarding 2>/dev/null
git -C /home/labuser/work/onboarding remote set-url origin /home/labuser/srv/git/tean.git
chmod -R a+rwX /home/labuser/srv/git /home/labuser/work/onboarding
