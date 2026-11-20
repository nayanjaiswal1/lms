cd /home/labuser/work/day-12/app
git switch -q main
git branch -f release/1.0 "$(git log --format=%H --grep='^Add health endpoint$' -1 main)"
