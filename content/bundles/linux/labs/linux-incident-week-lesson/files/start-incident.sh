#!/bin/bash
# Opens Black Friday's incidents on atlas. Run once: bash ~/work/start-incident.sh
set -euo pipefail
w=/home/labuser/work/incident
mkdir -p $w/var/log/brewbot $w/bin $w/etc $w/app
head -c 31457280 /dev/zero > $w/var/log/brewbot/debug.log
printf '2026-11-27 09:00:01 INFO brewbot started\n2026-11-27 09:00:02 INFO accepting orders\n' > $w/var/log/brewbot/app.log
cat > $w/bin/brewbot-worker <<'EOF'
#!/bin/bash
while true; do sleep 60; done
EOF
cat > $w/deploy.sh <<'EOF'
#!/bin/bash
mkdir -p /home/labuser/work/incident/app
echo deployed > /home/labuser/work/incident/app/deployed.ok
echo "Deploy complete"
EOF
chmod 644 $w/deploy.sh
printf 'name = brewbot\nport = 80800\nworkers = 4\n' > $w/etc/brewbot.conf
cat > $w/bin/brewbot-check <<'EOF'
#!/bin/bash
conf=/home/labuser/work/incident/etc/brewbot.conf
p=$(awk -F' = ' '$1 == "port" {print $2}' $conf)
if [[ "$p" =~ ^[0-9]+$ ]] && [ "$p" -ge 1 ] && [ "$p" -le 65535 ]; then
  echo "config OK"
else
  echo "ERROR: port '$p' out of range (1-65535) in $conf" >&2
  exit 1
fi
EOF
cat > $w/bin/brewctl <<'EOF'
#!/bin/bash
if [ "${1:-}" = status ]; then echo "brewbot: OK"; else echo "usage: brewctl status" >&2; exit 1; fi
EOF
chmod 755 $w/bin/brewbot-check $w/bin/brewctl $w/bin/brewbot-worker
mkdir -p $w/www
echo "brewbot storefront" > $w/www/index.html
printf 'name = brewbot-web\nbind = 127.0.0.1\nport = 8088\n' > $w/etc/brewbot-web.conf
cat > $w/bin/brewbot-web <<'EOF'
#!/bin/bash
w=/home/labuser/work/incident
bind=$(awk -F' = ' '$1 == "bind" {print $2}' $w/etc/brewbot-web.conf)
port=$(awk -F' = ' '$1 == "port" {print $2}' $w/etc/brewbot-web.conf)
cd $w/www && exec python3 -m http.server "$port" --bind "$bind"
EOF
chmod 755 $w/bin/brewbot-web
nohup bash $w/bin/brewbot-worker >/dev/null 2>&1 &
nohup $w/bin/brewbot-web >/dev/null 2>&1 &
touch $w/.incident-started
echo "PAGER: atlas disk 99% full, brewbot errors, deploy failing. Good luck."
