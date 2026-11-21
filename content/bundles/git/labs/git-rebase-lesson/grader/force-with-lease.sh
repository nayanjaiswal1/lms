r=/home/labuser/work/blog
# The squash must have happened (2 commits above main) and origin must carry exactly that rewritten branch.
[ "$(git -C $r rev-list --count main..feature/profile)" = 2 ] &&
[ "$(git -C $r ls-remote origin refs/heads/feature/profile | cut -f1)" = "$(git -C $r rev-parse feature/profile)" ] &&
[ "$(git -C $r ls-remote origin refs/heads/main | cut -f1)" = "$(git -C $r rev-parse main)" ] &&
[ "$(git -C $r rev-list --count origin/feature/profile)" = "$(git -C $r rev-list --count feature/profile)" ]
