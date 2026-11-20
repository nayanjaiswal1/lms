cd /home/labuser/work/day-19/project
F=/home/labuser/work/day-19/fork.git
git remote get-url fork >/dev/null 2>&1 || git remote add fork "$F"
git push -q -f fork topic/greeting-fix
mkdir -p ../outgoing
git request-pull origin/main "$F" topic/greeting-fix > ../outgoing/pull-request.txt
