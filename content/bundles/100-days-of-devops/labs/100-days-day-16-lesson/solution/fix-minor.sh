cd /home/labuser/work/day-16/greeter
c=$(git log main --format=%H --grep='^Add farewell command$' -1)
git tag -d v1.2.0 2>/dev/null || true
git tag -f -a v1.1.0 -m "Add farewell command" "$c"
