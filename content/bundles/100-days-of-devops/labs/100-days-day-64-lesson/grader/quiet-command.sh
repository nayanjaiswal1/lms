#!/bin/bash
D=/home/labuser/work/day-64
cd "$D" || exit 1
# Every ansible start and every module costs time and the verifier has 10 s, so the states the playbook must handle are
# built by hand and all runs go through ONE ansible process: a wrapper playbook imports site.yml and the changed tasks
# (handlers not counted) are counted per play.
export ANSIBLE_PYTHON_INTERPRETER=/usr/bin/python3 ANSIBLE_PIPELINING=True ANSIBLE_FORKS=1
SITE="- import_playbook: $D/site.yml"
conduct() { # conduct <wrapper text>: runs it, fills CH[play number] with the number of changed tasks
  local W OUT
  W=$(mktemp /tmp/d64.XXXXXX.yml); printf '%s\n' "$1" > "$W"
  OUT=$(ansible-playbook -i inventory.ini "$W" 2>&1); rm -f "$W"
  echo "$OUT" | grep -q 'unreachable=0 *failed=0' || return 1
  CH=(); local n=0 l h=0
  while IFS= read -r l; do
    case "$l" in
      "PLAY RECAP"*) break;;
      "PLAY ["*) n=$((n+1)); CH[$n]=0; h=0;;
      "RUNNING HANDLER"*) h=1;;
      "TASK ["*) h=0;;
      "changed: "*) [ "$h" = 0 ] && CH[$n]=$((CH[$n]+1));;
    esac
  done <<< "$OUT"
}

# A converged service except for a wrong port and a stale os.txt: exactly two tasks must report a change.
rm -rf out; mkdir -p out/app
printf 'port=1111\nmode=prod\n' > out/app/app.conf
printf 'restarted\n' > out/restart.log
printf 'stale\n' > out/os.txt
conduct "$SITE" || exit 1
# the port line and the os.txt copy change; the read-only uname command must not count
[ "${CH[1]}" = "2" ] || exit 1
[ "$(cat out/os.txt 2>/dev/null)" = "$(uname -s)" ] || exit 1
[ "$(sort out/app/app.conf)" = "$(printf 'mode=prod\nport=8080')" ] || exit 1
grep -q 'uname' site.yml && grep -q 'changed_when' site.yml || exit 1
[ "$(wc -l < out/restart.log)" = "2" ]
