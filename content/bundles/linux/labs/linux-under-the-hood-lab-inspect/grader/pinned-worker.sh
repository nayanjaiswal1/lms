p=$(pgrep -u labuser -f '^sleep 4001$' | head -1)
[ -n "$p" ] && [ "$(taskset -cp $p | awk -F': ' '{print $2}' | tr -d ' ')" = 0 ]
