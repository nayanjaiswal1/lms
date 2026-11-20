D=/home/labuser/work/day-24
[ -f "$D/ctx2/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx2/.dockerignore"; exit 1; }
T=$(mktemp -d); tag=mf24-allow-$$
trap 'rm -rf "$T"; docker rmi -f "$tag" >/dev/null 2>&1' EXIT
mkdir -p "$T/c" "$T/p"
cp -a "$D/ctx2/." "$T/c/"
# new files that appear later and must be ignored by default
mkdir -p "$T/c/deploy"; echo x > "$T/c/.env"; echo x > "$T/c/deploy/prod.key"; echo x > "$T/c/id_rsa"; echo x > "$T/c/extra.txt"
printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n' > "$T/p/Dockerfile"
docker build -q -t "$tag" -f "$T/p/Dockerfile" "$T/c" >/dev/null 2>&1 || { echo "docker build of ctx2 fails"; exit 1; }
got=$(docker run --rm "$tag" | sed 's#^/ctx/##' | sort)
want=$(printf '%s\n' requirements.txt src/main.py src/pkg/util.py | sort)
extra=$(comm -23 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
missing=$(comm -13 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
[ -z "$extra" ] || { echo "allow-list too wide, still in the image: $extra"; exit 1; }
[ -z "$missing" ] || { echo "allow-list too narrow, missing from the image: $missing"; exit 1; }
