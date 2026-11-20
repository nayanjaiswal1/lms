D=/home/labuser/work/day-91
cp "$D/.orig/Dockerfile" "$D/deploy/Dockerfile"; cp "$D/.orig/stack.yaml" "$D/deploy/stack.yaml"
while read -r ref dig; do
  case "$ref" in ''|'#'*) continue;; esac
  sed -i -E "s#^(FROM +)${ref}( |\$)#\1${ref}@${dig}\2#; s#^( *image: +)${ref}\$#\1${ref}@${dig}#" "$D/deploy/Dockerfile" "$D/deploy/stack.yaml"
done < "$D/digests.txt"
