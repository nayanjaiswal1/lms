w=/home/labuser/work/incident
sed -i 's/^bind = .*/bind = 0.0.0.0/' $w/etc/brewbot-web.conf
pkill -u labuser -f '^python3 -m http.server 8088' || true
sleep 1
nohup $w/bin/brewbot-web >/dev/null 2>&1 &
sleep 1