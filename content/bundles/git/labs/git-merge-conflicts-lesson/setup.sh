umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/config-app
mkdir /home/labuser/work/config-app && cd /home/labuser/work/config-app
git init -q
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
printf 'name=app\ntimeout=30\nlog=info\n' > app.conf
printf 'level=info\n' > logging.conf
M 2024-03-01 "Initial config"
git switch -q -c feature/timeout
printf 'name=app\ntimeout=45\nlog=info\nretries=3\n' > app.conf
M 2024-03-02 "Raise timeout to 45 and add retries"
git switch -q main
git switch -q -c feature/log-level
printf 'level=debug\n' > logging.conf
M 2024-03-03 "Enable debug logging"
git switch -q main
printf 'name=app\ntimeout=60\nlog=info\n' > app.conf
M 2024-03-04 "Raise timeout to 60"
printf 'level=warn\n' > logging.conf
M 2024-03-05 "Quiet logging"
chmod -R a+rwX /home/labuser/work/config-app
