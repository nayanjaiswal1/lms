cd ~/work && grep -v '^#' zeek/conn.log | awk -F'\t' '$5 !~ /^10\./' | sort -t$'\t' -k10,10nr | head -1 | cut -f5 > answers/upload.txt
