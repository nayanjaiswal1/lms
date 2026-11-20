r=/home/labuser/work/storefront
[ "$(git -C $r ls-remote origin refs/heads/main | cut -f1)" = "$(git -C $r rev-parse main)" ] &&
[ "$(git -C $r log main -1 --format=%s)" = "Merge feature/discount-banner" ] &&
[ "$(git -C $r rev-list --parents -n 1 main | wc -w)" = 3 ] &&
[ "$(git -C $r log main^1 -1 --format=%s)" = "Change greeting wording" ] &&
[ "$(git -C $r log main^2 -1 --format=%s)" = "Add discount banner" ] &&
[ -z "$(git -C $r status --porcelain)" ]
