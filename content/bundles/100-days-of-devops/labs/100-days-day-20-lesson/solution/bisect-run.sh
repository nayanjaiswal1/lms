cd /home/labuser/work/day-20/calc
git bisect reset >/dev/null 2>&1 || true
git switch -q main
git bisect start >/dev/null
git bisect bad main >/dev/null
git bisect good "$(git rev-list --max-parents=0 main)" >/dev/null
git bisect run ./test.sh >/dev/null 2>&1 || true
git bisect log > ../bisect.log
git bisect reset >/dev/null 2>&1
