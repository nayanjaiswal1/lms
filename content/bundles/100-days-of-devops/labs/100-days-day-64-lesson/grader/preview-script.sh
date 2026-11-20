#!/bin/bash
D=/home/labuser/work/day-64
cd "$D" || exit 1
export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
[ -f preview.sh ] || exit 1
rm -rf out
# A converged state with a wrong port, built by hand so no extra ansible run is needed.
bad=$((RANDOM % 8000 + 1000))
mkdir -p out/app
printf 'port=%s\nmode=prod\n' "$bad" > out/app/app.conf
printf 'restarted\n' > out/restart.log
before=$(sha256sum out/app/app.conf out/restart.log)
out=$(bash preview.sh 2>&1); rc=$?
after=$(sha256sum out/app/app.conf out/restart.log)
rm -rf out
[ "$rc" -eq 0 ] && [ "$before" = "$after" ] || exit 1
echo "$out" | grep -q 'PLAY RECAP' || exit 1
echo "$out" | grep -qx -- "-port=$bad" || exit 1
echo "$out" | grep -qx -- '+port=8080'
