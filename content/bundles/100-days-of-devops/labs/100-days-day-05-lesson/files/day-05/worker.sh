#!/bin/bash
# A well-behaved daemon: cleans up when asked to terminate.
D=/home/labuser/work/day-05
token="$RANDOM$RANDOM"
echo "$token" > "$D/.worker.token"
echo $$ > "$D/worker.pid"
echo "started" > "$D/worker.log"
trap 'echo "TERM:$token" >> "$D/worker.log"; exit 0' TERM
while true; do sleep 1 & wait $!; done
