a=/home/labuser/work/audit/tools
[ "$(stat -c %a $a/.helper)" = 755 ] && [ "$(stat -c %a $a/brewstat)" = 4755 ]
