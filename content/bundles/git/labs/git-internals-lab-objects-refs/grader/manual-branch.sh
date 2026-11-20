r=/home/labuser/work/vault
[ "$(git -C $r rev-parse --verify -q refs/heads/manual)" = "$(git -C $r rev-parse main~1)" ]
