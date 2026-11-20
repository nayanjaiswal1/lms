cd /home/labuser/work/day-19/project
git merge --abort >/dev/null 2>&1 || true
git switch -q main
a=$(git log main --author=alice@example.com --format=%H -1)
if [ -n "$a" ]; then git reset -q --hard "$a"; else git reset -q --hard origin/main; fi
git pull -q --no-rebase --no-ff --no-edit /home/labuser/work/day-19/bob.git retry-logic