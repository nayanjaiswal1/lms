#!/bin/bash
D=/home/labuser/work/day-04
[ "$(stat -c %a "$D/deploy.sh")" = 750 ] && [ "$(stat -c %a "$D/secrets.env")" = 600 ] && [ "$(stat -c %a "$D/public.html")" = 644 ]
