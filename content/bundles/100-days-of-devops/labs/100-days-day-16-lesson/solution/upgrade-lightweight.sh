cd /home/labuser/work/day-16/greeter
c=$(git log main --format=%H --grep='^Fix greet typo$' -1)
git tag -f -a v1.0.1 -m "Fix greeting typo" "$c"
