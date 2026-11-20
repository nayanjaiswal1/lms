r=/home/labuser/work/shop-release
h=$r/.githooks/commit-msg
[ "$(git -C $r config --get core.hooksPath)" = .githooks ] && [ -x "$h" ] &&
t=$(mktemp) && echo "fix stuff" > "$t" && ! (cd $r && "$h" "$t" >/dev/null 2>&1) &&
echo "SHOP-42: Add coupon support" > "$t" && (cd $r && "$h" "$t" >/dev/null 2>&1)
