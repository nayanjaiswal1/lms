cd /home/labuser/work/day-93
{ git -C svc log -G'^pool_size: 2$' --format=%h --reverse -- config.yaml | head -1; echo cause=pool_exhausted; } > culprit.txt
