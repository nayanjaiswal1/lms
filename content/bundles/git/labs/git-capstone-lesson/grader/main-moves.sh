r=/home/labuser/work/storefront
git -C $r log origin/main --format=%s | grep -qx "Change greeting wording" &&
[ "$(git -C $r rev-parse origin/main)" = "$(git -C $r ls-remote origin refs/heads/main | cut -f1)" ]
