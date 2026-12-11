cd /home/labuser/work && mkdir -p answers /tmp/.target/public /tmp/.target/secret
[ -f .lab/app.py ] && mv -f .lab/app.py /tmp/.target/app.py
printf 'Masala chai 40\nFilter coffee 50\n' > /tmp/.target/public/menu.txt
echo 'FLAG{dot-dot-slash-escapes-the-folder}' > /tmp/.target/secret/flag.txt
echo 'FLAG{semicolons-run-commands}' > /tmp/.target/cmd-flag.txt
for i in $(seq 40); do curl -sf -o /dev/null --max-time 1 http://127.0.0.1:8080/ && exit 0; sleep 0.5; done
exit 1
