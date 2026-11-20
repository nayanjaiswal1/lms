#!/bin/bash
D=/home/labuser/work/day-03
[ -f "$D/create-user.sh" ] || exit 1
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
printf '#!/bin/bash\nprintf "%%s\\n" "$@" > "$STUB_OUT"\n' > "$t/useradd"
printf '#!/bin/bash\nexec "$@"\n' > "$t/sudo"
chmod +x "$t/useradd" "$t/sudo"
STUB_OUT="$t/args" PATH="$t:$PATH" bash "$D/create-user.sh" >/dev/null 2>&1 || exit 1
[ -s "$t/args" ] || exit 1
mapfile -t A < "$t/args"
sys=0; home=; shell=; groups=; user=
i=0
while [ $i -lt ${#A[@]} ]; do
  a=${A[$i]}
  case $a in
    -r|--system|-rm|-mr) sys=1 ;;
    -m|-M|--create-home|--no-create-home) ;;
    -d|--home-dir) i=$((i+1)); home=${A[$i]} ;;
    --home-dir=*) home=${a#*=} ;;
    -s|--shell) i=$((i+1)); shell=${A[$i]} ;;
    --shell=*) shell=${a#*=} ;;
    -g|--gid|-G|--groups) i=$((i+1)); groups="$groups,${A[$i]}" ;;
    --gid=*|--groups=*) groups="$groups,${a#*=}" ;;
    -*) ;;
    *) user=$a ;;
  esac
  i=$((i+1))
done
[ "$sys" = 1 ] && [ "$home" = /var/lib/svc-backup ] && [ "$shell" = /usr/sbin/nologin ] \
  && [ "$user" = svc-backup ] && tr ',' '\n' <<<"$groups" | grep -qx backup
