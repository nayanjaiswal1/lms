D=/home/labuser/work/day-29/runtime
cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
jq -e '(.services|keys)==["app"] and (.services.app.ports|map(select(.target==8080))|length==1)' <<<"$cfg" >/dev/null || { echo "keep one service named app that publishes container port 8080"; exit 1; }
P=d29r$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network rm "${P}_default" >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$D/server.py" "$T/"
printf 'services:\n  app:\n    ports: !override ["18029:8080"]\n' > "$T/override.yaml"
(cd "$T" && timeout 40 docker compose -p "$P" -f compose.yaml -f override.yaml up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=app")
[ -n "$c" ] || { echo "the app container is not running (docker compose logs app): a read-only root needs the tmpfs and the server must still start"; exit 1; }
ins=$(docker inspect "$c" | jq '.[0]')
chk() { jq -e "$2" <<<"$ins" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'remove privileged: true' '.HostConfig.Privileged==false'
chk 'remove cap_add and drop every capability: cap_drop: [ALL]' '((.HostConfig.CapAdd // [])==[]) and ((.HostConfig.CapDrop // [])|index("ALL")!=null)'
chk 'never mount the docker socket into a container' '[.Mounts[].Source|select(test("docker.sock"))]|length==0'
chk 'run as a non-root user: user: "10001:10001"' '.Config.User|test("^10001")'
chk 'make the root filesystem read only: read_only: true' '.HostConfig.ReadonlyRootfs==true'
chk 'block privilege gain: security_opt: [no-new-privileges:true]' '(.HostConfig.SecurityOpt // [])|map(select(startswith("no-new-privileges")))|length>0'
chk 'give scratch space with a tmpfs at /tmp' '(.HostConfig.Tmpfs // {})|has("/tmp")'
chk 'limit processes: pids_limit between 1 and 200' '(.HostConfig.PidsLimit // 0)|(.>=1 and .<=200)'
chk 'limit memory: mem_limit (for example 256m)' '(.HostConfig.Memory // 0)>0'
chk 'keep the same image (python:3.12-alpine)' '.Config.Image=="python:3.12-alpine"'
# what the process itself sees
st=
for i in $(seq 1 20); do st=$(curl -s -m 2 localhost:18029) && [ -n "$st" ] && break; sleep 0.5; done
[ -n "$st" ] || { echo "the server does not answer on 8080 (docker compose logs app)"; exit 1; }
jq -e '.uid==10001' <<<"$st" >/dev/null || { echo "the process must run as uid 10001"; exit 1; }
jq -e '.cap_eff=="0000000000000000"' <<<"$st" >/dev/null || { echo "the process still has capabilities: cap_drop: [ALL]"; exit 1; }
jq -e '.no_new_privs=="1"' <<<"$st" >/dev/null || { echo "no-new-privileges is not in effect"; exit 1; }
jq -e '.root_fs_writable==false and .tmp_writable==true' <<<"$st" >/dev/null || { echo "the root filesystem must be read only while /tmp stays writable (tmpfs)"; exit 1; }
jq -e '.docker_sock==false' <<<"$st" >/dev/null || { echo "the docker socket is still visible inside the container"; exit 1; }
