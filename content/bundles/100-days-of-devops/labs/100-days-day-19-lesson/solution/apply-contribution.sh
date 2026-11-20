cd /home/labuser/work/day-19/project
git am --abort >/dev/null 2>&1 || true
git switch -q main
git reset -q --hard origin/main
git am -q --signoff /home/labuser/work/day-19/incoming/*.patch
