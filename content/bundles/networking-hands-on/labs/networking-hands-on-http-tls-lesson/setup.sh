cd /home/labuser/work && mkdir -p answers /tmp/.target && T=/tmp/.target
if [ -f .lab/srv.py ]; then
  mv -f .lab/srv.py $T/srv.py
  openssl rand -hex 8 > $T/token
  openssl req -x509 -newkey rsa:2048 -nodes -keyout $T/ca.key -out ca.pem -days 365 -subj "/O=ShopX/CN=ShopX Lab CA" 2>/dev/null
  openssl req -newkey rsa:2048 -nodes -keyout $T/server.key -out $T/server.csr -subj "/O=ShopX/CN=localhost" 2>/dev/null
  printf 'subjectAltName=DNS:localhost,IP:127.0.0.1\n' > $T/ext
  openssl x509 -req -in $T/server.csr -CA ca.pem -CAkey $T/ca.key -CAcreateserial -out $T/server.pem -days 90 -extfile $T/ext 2>/dev/null
  openssl req -x509 -newkey rsa:2048 -nodes -keyout $T/self.key -out $T/self.pem -days 30 -subj "/CN=admin.shopx.test" 2>/dev/null
  rm -f $T/ca.key $T/server.csr
  touch $T/ready
fi
for i in $(seq 40); do curl -s --cacert ca.pem https://localhost:8443/ | grep -q token= && exit 0; sleep 0.5; done
exit 1
