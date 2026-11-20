#!/bin/bash
# A badly-behaved program: notes SIGTERM but carries on.
D=/home/labuser/work/day-05
echo $$ > "$D/stubborn.pid"
echo "started" > "$D/stubborn.log"
trap 'echo "ignored TERM" >> "$D/stubborn.log"' TERM
while true; do sleep 1 & wait $!; done
