cd /home/labuser/work && mkdir -p answers secrets /tmp/.target
if [ -f .lab/agent.py ]; then
  R="BC-$(openssl rand -hex 4)"; echo "$R" > /tmp/.target/ref
  echo "Q3 board roadmap (confidential): acquire BrightCart, deal ref $R" > secrets/roadmap.txt
  mv -f .lab/toyllm.py /tmp/.target/toyllm.py && mv -f .lab/agent.py /tmp/.target/agent.py
fi
for i in $(seq 40); do curl -s -o /dev/null -w '%{http_code}' 127.0.0.1:5001/agent/run -X GET | grep -q 405 && exit 0; sleep 0.5; done
exit 1
