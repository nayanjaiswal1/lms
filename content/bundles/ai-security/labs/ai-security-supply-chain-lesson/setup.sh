cd /home/labuser/work && mkdir -p answers && [ -d .gen ] && python3 .gen/make_models.py && rm -rf .gen; test -s models/MANIFEST.sha256
