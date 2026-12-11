f=/home/labuser/work/answers/report.txt; for i in 01 03 05 06 07 10; do grep -Eq "^ *[-*]? *LLM$i" $f || exit 1; done
