tr -d '[:space:]' < /home/labuser/work/answers/callable.txt | grep -Eqx '(os|posix)\.system'
