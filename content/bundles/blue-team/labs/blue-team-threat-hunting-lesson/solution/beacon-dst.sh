cd ~/work && grep -v '^#' zeek/conn.log | awk -F'\t' '$5 !~ /^10\./ {print $3, $5}' | sort | uniq -c | sort -rn | awk 'NR==1{print $3}' > answers/beacon.txt
