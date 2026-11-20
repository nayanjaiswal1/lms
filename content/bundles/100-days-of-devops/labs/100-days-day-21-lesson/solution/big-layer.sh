D=/home/labuser/work/day-21
docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0 | sort -t'|' -k1,1nr | head -1 | cut -d'|' -f2- > $D/big-layer.txt
