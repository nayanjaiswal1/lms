cd /home/labuser/work/day-04
printf '#!/bin/bash\numask 077\ntouch vault.txt\nmkdir vault.d\n' > private-umask.sh
