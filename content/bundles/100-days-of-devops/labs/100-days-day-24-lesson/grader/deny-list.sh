D=/home/labuser/work/day-24
[ -f "$D/ctx/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx/.dockerignore"; exit 1; }
T=$(mktemp -d); tag=mf24-deny-$$
trap 'rm -rf "$T"; docker rmi -f "$tag" >/dev/null 2>&1' EXIT
mkdir -p "$T/c" "$T/p"
cp -a "$D/ctx/." "$T/c/"
# files the student never saw: junk in directories that do not exist in the lab context
mkdir -p "$T/c/pkg/__pycache__" "$T/c/docs/deep"
echo x > "$T/c/pkg/__pycache__/z.pyc"; echo x > "$T/c/docs/deep/more.md"; echo x > "$T/c/CHANGELOG.md"
printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n' > "$T/p/Dockerfile"
docker build -q -t "$tag" -f "$T/p/Dockerfile" "$T/c" >/dev/null 2>&1 || { echo "docker build of ctx fails"; exit 1; }
got=$(docker run --rm "$tag" | sed 's#^/ctx/##' | sort)
want=$(printf '%s\n' Dockerfile .dockerignore requirements.txt app.py src/main.py src/util.py .env.example README.md | sort)
extra=$(comm -23 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
missing=$(comm -13 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
[ -z "$extra" ] || { echo "these files still reach the image but should not: $extra"; exit 1; }
[ -z "$missing" ] || { echo "these files no longer reach the image but the build needs them: $missing"; exit 1; }
