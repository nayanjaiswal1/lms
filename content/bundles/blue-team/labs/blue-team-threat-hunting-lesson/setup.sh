cd /home/labuser/work && mkdir -p answers && [ -d .gen ] && python3 .gen/make_zeek.py && rm -rf .gen; test -s zeek/conn.log
