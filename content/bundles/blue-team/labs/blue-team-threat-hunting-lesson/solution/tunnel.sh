cd ~/work && grep -v '^#' zeek/dns.log | awk -F'\t' 'length($8)>50{print $8}' | awk -F. '{print $(NF-2)"."$(NF-1)"."$NF}' | sort | uniq -c | sort -rn | awk 'NR==1{print $2}' > answers/tunnel.txt
