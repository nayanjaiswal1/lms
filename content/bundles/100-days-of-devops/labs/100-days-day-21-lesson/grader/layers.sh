D=/home/labuser/work/day-21
f=$D/layers.txt
[ -s "$f" ] || { echo "layers.txt not found: write your two numbers to /home/labuser/work/day-21/layers.txt"; exit 1; }
docker image inspect app:1.0 >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
n=$(docker image inspect app:1.0 --format '{{len .RootFS.Layers}}')
h=$(docker history -q app:1.0 | wc -l)
m=$((h - n))
t=$(tr -d ' \t' < "$f")
echo "$t" | grep -qx "layers=$n" || { echo "the line layers=<number> is missing or wrong: count the entries of RootFS.Layers, not the history lines"; exit 1; }
echo "$t" | grep -qx "metadata-steps=$m" || { echo "the line metadata-steps=<number> is missing or wrong: count the history entries that did not create a layer"; exit 1; }
