f=/home/labuser/work/answers/open-ports.txt
[ -f $f ] || exit 1
want=$(for p in 8080 8081 9090; do timeout 2 bash -c "</dev/tcp/127.0.0.1/$p" 2>/dev/null && echo $p; done)
[ -n "$want" ] && [ "$(grep -o '[0-9]\+' $f | sort -n | tr '\n' ' ')" = "$(echo $want | tr ' ' '\n' | sort -n | tr '\n' ' ')" ]
