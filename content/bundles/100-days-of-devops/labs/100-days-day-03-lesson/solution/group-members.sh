cd /home/labuser/work/day-03
{ awk -F: '$4 == 1010 {print $1}' etc-copy/passwd; awk -F: '$1 == "deploy" {print $4}' etc-copy/group | tr ',' '\n'; } | sort -u > deploy-members.txt
