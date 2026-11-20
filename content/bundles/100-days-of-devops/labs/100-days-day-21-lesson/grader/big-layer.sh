D=/home/labuser/work/day-21
f=$D/big-layer.txt
[ -s "$f" ] || { echo "big-layer.txt not found"; exit 1; }
docker image inspect app:1.0 >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
norm() { sed -E 's/ *# buildkit *$//; s#^RUN /bin/sh -c #RUN #' | tr -s ' \t\n' ' ' | sed 's/^ //;s/ $//' | tr A-Z a-z; }
want=$(docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0 | sort -t'|' -k1,1nr | head -1 | cut -d'|' -f2- | norm)
got=$(norm < "$f")
[ "$got" = "$want" ] || { echo "that is not the instruction that created the largest layer (compare the sizes in docker history --no-trunc --human=false app:1.0)"; exit 1; }
