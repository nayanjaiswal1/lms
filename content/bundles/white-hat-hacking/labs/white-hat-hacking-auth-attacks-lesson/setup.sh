cd /home/labuser/work && mkdir -p answers /tmp/.target
[ -f .lab/app.py ] && mv -f .lab/app.py /tmp/.target/app.py
{ echo "ravi:$(openssl passwd -6 -salt Xq81mZ monkey123):19700:0:99999:7:::"
  echo "anita:$(openssl passwd -6 -salt 7GhP2k 'Tr0ub4dor&3-not-in-list'):19700:0:99999:7:::"; } > shadow.txt
python3 -c 'import jwt; print(jwt.encode({"sub": "priya", "role": "user"}, "shopx2024", algorithm="HS256"))' > token.txt
for i in $(seq 40); do curl -sf -o /dev/null --max-time 1 http://127.0.0.1:8080/ && exit 0; sleep 0.5; done
exit 1
