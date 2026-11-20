cd ~/work/config-app
git config rerere.enabled true
git merge feature/log-level || true
printf 'level=warn\n' > logging.conf
git add logging.conf
git commit --no-edit