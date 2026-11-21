r=/home/labuser/work/vault
want="$(git -C $r rev-parse main~1)"
[ -n "$want" ] && [ "$(git -C $r rev-parse --verify -q refs/heads/manual)" = "$want" ]
