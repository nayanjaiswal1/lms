r=/home/labuser/work/onboarding
[ "$(git --git-dir=/home/labuser/srv/git/team.git show main:welcome.txt)" = "Hello from the new developer" ] &&
[ "$(git --git-dir=/home/labuser/srv/git/team.git log -1 --format=%s main)" = "Add welcome note" ] &&
[ "$(git -C $r rev-parse HEAD)" = "$(git --git-dir=/home/labuser/srv/git/team.git rev-parse main)" ]
