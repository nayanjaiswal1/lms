D=/home/labuser/work/day-28/secrets
cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
pw=$(cat /home/labuser/work/day-28/.orig/pw)
case "$cfg" in *"$pw"*) echo "the password is still written in clear text in the rendered configuration (environment?): move it to a secret file"; exit 1;; esac
grep -q "$pw" "$D/compose.yaml" && { echo "compose.yaml still contains the password"; exit 1; }
chk 'db must not define POSTGRES_PASSWORD at all' '(.services.db.environment // {})|has("POSTGRES_PASSWORD")|not'
chk 'db must read the password from POSTGRES_PASSWORD_FILE=/run/secrets/db_password' '.services.db.environment.POSTGRES_PASSWORD_FILE=="/run/secrets/db_password"'
chk 'declare a top-level secret db_password backed by the file ./db_password.txt' '.secrets.db_password.file|endswith("/secrets/db_password.txt")'
chk 'grant the secret to the db service (secrets: [db_password])' '.services.db.secrets|map(.source)|index("db_password")!=null'
[ -s "$D/db_password.txt" ] || { echo "db_password.txt must keep its content"; exit 1; }
[ "$(cat $D/db_password.txt)" = "$pw" ] || { echo "db_password.txt must not change"; exit 1; }
# runtime: a copy of the project with a password the student never saw
P=d28s$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network rm "${P}_default" >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$T/"
fresh=fresh-$RANDOM-$RANDOM-$RANDOM
printf %s "$fresh" > "$T/db_password.txt"
(cd "$T" && timeout 40 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=db")
[ -n "$c" ] || { echo "the db container is not running after docker compose up -d"; exit 1; }
[ "$(docker exec "$c" cat /run/secrets/db_password 2>/dev/null)" = "$fresh" ] || { echo "the secret file must be mounted at /run/secrets/db_password inside db and contain the password from ./db_password.txt"; exit 1; }
env=$(docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$c")
case "$env" in *"$fresh"*|*"$pw"*) echo "the password is visible in docker inspect (container environment)"; exit 1;; esac
grep -qx 'POSTGRES_PASSWORD_FILE=/run/secrets/db_password' <<<"$env" || { echo "the container must have POSTGRES_PASSWORD_FILE=/run/secrets/db_password"; exit 1; }
