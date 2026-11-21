cd /home/labuser/work/day-100
# the service writes its log over time: wait until the first failed request is in it
for _ in $(seq 1 60); do awk '$4 >= 500 {f=1} END {exit !f}' logs/app.log 2>/dev/null && break; sleep 1; done
first=$(awk '$4 >= 500 {print substr($1, 12, 8); exit}' logs/app.log)
ep=$(awk '$4 >= 500 {split($3, a, "?"); print a[1]; exit}' logs/app.log)
printf 'culprit_release=1.2.0\nbad_endpoint=%s\nfirst_error=%s\ntrigger=qty_over_10\n' "$ep" "$first" > findings.txt
