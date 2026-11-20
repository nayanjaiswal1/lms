cd /home/labuser/work/day-100
first=$(awk '$4 >= 500 {print substr($1, 12, 8); exit}' logs/app.log)
ep=$(awk '$4 >= 500 {split($3, a, "?"); print a[1]; exit}' logs/app.log)
printf 'culprit_release=1.2.0\nbad_endpoint=%s\nfirst_error=%s\ntrigger=qty_over_10\n' "$ep" "$first" > findings.txt
