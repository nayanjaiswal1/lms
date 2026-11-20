cd /home/labuser/work/day-03
printf '#!/bin/bash\nuseradd -r -d /var/lib/svc-backup -s /usr/sbin/nologin -G backup svc-backup\n' > create-user.sh
