f=/home/labuser/work/answers/axfr.txt; grep -q 'jenkins.shopx.test' $f && [ "$(grep -c 'IN[[:space:]]*SOA' $f)" -ge 2 ]
