cd /home/labuser/work/day-08
: > ports.txt
for f in port closedport; do
  p=$(cat "$f")
  if nc -z -w 1 127.0.0.1 "$p"; then echo "$p open"; else echo "$p closed"; fi >> ports.txt
done