r=/home/labuser/work/app
[ "$(git -C $r config branch.feature/login.remote)" = origin ] &&
[ "$(git -C $r config branch.feature/login.merge)" = refs/heads/feature/login ] &&
git -C $r log feature/login --format=%s | grep -qx "Add login form"
