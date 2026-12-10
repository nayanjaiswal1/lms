cd /home/labuser/work && mkdir -p answers && [ -d .gen ] && python3 .gen/make_logs.py && rm -rf .gen; test -s logs/auth.log
