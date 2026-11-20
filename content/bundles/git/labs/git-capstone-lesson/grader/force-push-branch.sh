r=/home/labuser/work/storefront
[ "$(git -C $r ls-remote origin refs/heads/feature/discount-banner | cut -f1)" = "$(git -C $r rev-parse feature/discount-banner)" ] &&
[ "$(git -C $r log origin/feature/discount-banner -1 --format=%s)" = "Add discount banner" ]
