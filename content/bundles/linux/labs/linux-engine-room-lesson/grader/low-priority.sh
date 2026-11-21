# the process may still be starting when the check runs
for _ in 1 2 3 4 5 6; do
  p=$(pgrep -u labuser -f '^sleep 3002$' | head -1)
  [ -n "$p" ] && break
  sleep 0.5
done
[ -n "$p" ] && [ "$(ps -o ni= -p $p | tr -d ' ')" = 15 ]
