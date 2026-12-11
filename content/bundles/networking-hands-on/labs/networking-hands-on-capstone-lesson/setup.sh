cd /home/labuser/work && mkdir -p answers && [ -d .gen ] && python3 .gen/make_pcap.py && rm -rf .gen; test -s incident.pcap
