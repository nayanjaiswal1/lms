r=/home/labuser/work/storefront
[ "$(git -C $r cat-file -t v1.1.0)" = tag ] &&
git -C $r tag -n1 v1.1.0 | grep -q 'Release 1.1.0' &&
[ "$(git -C $r ls-remote origin 'refs/tags/v1.1.0^{}' | cut -f1)" = "$(git -C $r rev-parse main)" ]
