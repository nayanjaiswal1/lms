cd /home/labuser/work/day-14/config
git rebase --abort 2>/dev/null || true
git merge --abort 2>/dev/null || true
git switch -q feature/ports
git reset -q --hard beaba5c106a1eb330b76c9552a64d81400dca7a3
git rebase main >/dev/null 2>&1 || true
printf 'http=8080\nhttps=8443\nadmin=9000\n' > ports.conf
git add ports.conf
GIT_EDITOR=true git rebase --continue >/dev/null
git switch -q main
