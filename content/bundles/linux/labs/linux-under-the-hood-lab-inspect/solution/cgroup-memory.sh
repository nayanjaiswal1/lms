cg=$(cut -d: -f3 /proc/self/cgroup | head -1)
cat "/sys/fs/cgroup${cg%/}/memory.max" > /home/labuser/work/answers/memory-max.txt
