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

rm -rf out
conduct "$SITE
$SITE
$SITE
  vars:
    app_port: 9090" || exit 1
# play 1 converges, play 2 changes nothing, play 3 (app_port 9090) rewrites the port
[ "${CH[1]}" -gt 0 ] && [ "${CH[2]}" = "0" ] && [ "${CH[3]}" -gt 0 ] || exit 1
[ "$(sort out/app/app.conf)" = "$(printf 'mode=prod\nport=9090')" ]
