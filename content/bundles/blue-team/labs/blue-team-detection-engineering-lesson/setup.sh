cd /home/labuser/work && mkdir -p answers && [ -d .gen ] && python3 .gen/make_events.py && rm -rf .gen; test -s events.jsonl
