D=/home/labuser/work/day-21
n=$(docker image inspect app:1.0 --format '{{len .RootFS.Layers}}')
h=$(docker history -q app:1.0 | wc -l)
printf 'layers=%s\nmetadata-steps=%s\n' "$n" "$((h - n))" > $D/layers.txt
