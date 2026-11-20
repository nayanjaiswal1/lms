cat > /home/labuser/work/day-71/validate.sh <<'SH'
#!/bin/bash
# usage: validate.sh dashboard.json  (exit 0 = valid)
jq -e '
  (.uid|type=="string" and length>0)
  and ([.panels[].id]|length==(unique|length))
  and all(.panels[]; (.targets|type=="array" and length>0) and all(.targets[]; .expr|type=="string" and length>0))
  and all(.panels[]; .gridPos.x + .gridPos.w <= 24)
' "$1" >/dev/null 2>&1
SH
chmod +x /home/labuser/work/day-71/validate.sh
