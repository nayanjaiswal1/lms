cd /home/labuser/work && mkdir -p answers && cp rules.v4 .rules.orig 2>/dev/null; [ -d .gen ] && python3 .gen/make_pcap.py && rm -rf .gen; test -s nat.pcap
