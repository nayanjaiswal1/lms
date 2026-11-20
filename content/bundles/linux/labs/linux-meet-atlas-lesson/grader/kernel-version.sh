f=/home/labuser/work/answers/kernel.txt
[ -f $f ] && [ "$(tr -d '[:space:]' < $f)" = "$(uname -r)" ]
