ps -u labuser -o pid=,rss= --sort=-rss | head -1 | awk '{print $1}' > /home/labuser/work/answers/mem-hog-pid.txt
