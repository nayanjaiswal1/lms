#!/bin/bash
D=/home/labuser/work/day-09
out=""
for _ in 1 2 3 4; do
  out=$(ssh -i "$D/id_lab" -p 2222 -o BatchMode=yes -o IdentitiesOnly=yes -o StrictHostKeyChecking=no \
    -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5 127.0.0.1 'id -un' 2>/dev/null) && break
  sleep 1
done
[ "$out" = labuser ]
