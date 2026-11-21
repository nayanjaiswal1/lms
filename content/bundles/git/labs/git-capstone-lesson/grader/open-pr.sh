r=/home/labuser/work/storefront
tip="$(git -C $r rev-parse --verify -q feature/discount-banner)"
[ -n "$tip" ] &&
[ "$(git -C $r ls-remote origin refs/heads/feature/discount-banner | cut -f1)" = "$tip" ] &&
[ "$(git -C $r rev-parse --verify -q feature/discount-banner@{upstream})" = "$tip" ]
