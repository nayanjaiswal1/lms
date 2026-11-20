cd /home/labuser/work/day-71
jq '.uid="checkout-health" | .schemaVersion=39
  | (.panels[1].targets[0].expr) = "sum(rate(http_requests_total{code=\"500\"}[5m]))"
  | (.panels[2].id) = 3
  | (.panels[3].gridPos) = {"h":8,"w":12,"x":12,"y":8}' .orig/broken-dashboard.json > broken-dashboard.json
