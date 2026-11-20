cd /home/labuser/work/day-16/greeter
c=$(git log main --format=%H --grep='^Add greet command$' -1)
git tag -f -a v1.0.0 -m "First stable release" "$c"
