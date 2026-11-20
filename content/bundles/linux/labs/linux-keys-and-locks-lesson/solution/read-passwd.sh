awk -F: '$1 == "labuser" {print $3, $7}' /etc/passwd > /home/labuser/work/answers/passwd-check.txt
