cd /home/labuser/work/day-06
sed -i 's#^ExecStart=.*#ExecStart=/home/labuser/work/day-06/hello.sh#; s#^Restart=.*#Restart=on-failure#' broken.service
