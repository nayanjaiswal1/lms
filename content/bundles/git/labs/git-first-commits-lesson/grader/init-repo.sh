r=/home/labuser/work/hello
[ "$(git -C $r rev-parse --is-inside-work-tree)" = true ] &&
[ "$(git -C $r symbolic-ref HEAD)" = refs/heads/main ]
