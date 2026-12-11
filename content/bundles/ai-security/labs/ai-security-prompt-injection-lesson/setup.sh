cd /home/labuser/work && mkdir -p answers /tmp/.target
if [ -f .lab/app.py ]; then
  echo "STAFF-$(openssl rand -hex 4 | tr a-f A-F)" > /tmp/.target/code
  mv -f .lab/toyllm.py /tmp/.target/toyllm.py && mv -f .lab/app.py /tmp/.target/app.py
fi
for i in $(seq 40); do curl -s -X POST -H 'Content-Type: application/json' -d '{"message":"hi"}' 127.0.0.1:5000/chat | grep -q ShopX && exit 0; sleep 0.5; done
exit 1
