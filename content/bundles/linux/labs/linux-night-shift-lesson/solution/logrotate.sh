mkdir -p /home/labuser/work/logrotate
printf '/var/log/brewbot/*.log {\n    daily\n    rotate 7\n    compress\n    missingok\n    notifempty\n}\n' > /home/labuser/work/logrotate/brewbot
