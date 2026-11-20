D=/home/labuser/work/day-75
S=$D/slo.sh
[ -s "$S" ] || exit 1
chk() { # expected args...
  want=$1; shift
  got=$(timeout 10 bash "$S" "$@" 2>/dev/null </dev/null) || return 1
  [ "$got" = "$want" ]
}
chk 43.2 budget 99.9 30 || exit 1
chk 50.4 budget 99.5 7 || exit 1
chk 13.0 budget 99.99 90 || exit 1
chk 5256.0 budget 99 365 || exit 1
chk 14.4 burn 99.9 0.0144 || exit 1
chk 5.0 burn 99 0.05 || exit 1
chk 4.0 burn 99.95 0.002 || exit 1
chk 0.0 burn 99.9 0 || exit 1
chk 50.0 remaining 99.9 99.95 || exit 1
chk -100.0 remaining 99.9 99.8 || exit 1
chk 40.0 remaining 99 99.4 || exit 1
chk 0.0 remaining 99.9 99.9 || exit 1
# invalid input: non-zero exit and nothing on stdout
for args in "budget 100 30" "burn 100 0.1" "remaining 100 99" "nonsense 1 2" "budget 99.9" ""; do
  out=$(timeout 10 bash "$S" $args 2>/dev/null </dev/null); rc=$?
  [ "$rc" -ne 0 ] && [ -z "$out" ] || exit 1
done
exit 0
