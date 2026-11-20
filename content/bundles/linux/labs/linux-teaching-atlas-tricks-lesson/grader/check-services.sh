s=/home/labuser/work/scripts/check-services.sh
[ -x $s ] || exit 1
out=$($s /home/labuser/work/scripts/services.txt); rc=$?
[ $rc -eq 2 ] && [ "$out" = "$(printf 'ALERT: brewbot is stopped\nALERT: redis is failed')" ] || exit 1
printf 'a running\nb running\n' > /tmp/vb-ok.txt
out=$($s /tmp/vb-ok.txt); rc=$?
rm -f /tmp/vb-ok.txt
[ $rc -eq 0 ] && [ -z "$out" ]
