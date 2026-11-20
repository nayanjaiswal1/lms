D=/home/labuser/work/day-09
SSH_AUTH_SOCK=$D/agent.sock ssh-add -l >/dev/null 2>&1 && rc=0 || rc=$?
if [ "$rc" -eq 2 ]; then
  rm -f "$D/agent.sock"
  ssh-agent -a "$D/agent.sock" >/dev/null 2>&1 </dev/null
fi
SSH_AUTH_SOCK=$D/agent.sock ssh-add "$D/id_lab"