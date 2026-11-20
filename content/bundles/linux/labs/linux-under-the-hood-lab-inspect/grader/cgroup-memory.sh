cg=$(cut -d: -f3 /proc/self/cgroup | head -1)
want=$(cat "/sys/fs/cgroup${cg%/}/memory.max" 2>/dev/null || echo none)
[ "$(tr -d '[:space:]' < /home/labuser/work/answers/memory-max.txt)" = "$want" ]
