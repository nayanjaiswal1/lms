cat > /home/labuser/work/day-75/slo.sh <<'SH'
#!/bin/bash
# slo.sh budget SLO DAYS       -> allowed bad minutes in the window
# slo.sh burn SLO ERROR_RATIO  -> burn rate (1.0 = spending the budget exactly on schedule)
# slo.sh remaining SLO SLI     -> percent of the error budget left (SLO and SLI in percent)
cmd=${1:-}; slo=${2:-}; x=${3:-}
if [ $# -ne 3 ] || ! awk -v s="$slo" 'BEGIN { exit !(s + 0 < 100 && s + 0 > 0) }'; then
  echo "usage: slo.sh budget|burn|remaining SLO(0-100, exclusive) VALUE" >&2; exit 2
fi
case "$cmd" in
  budget)    awk -v s="$slo" -v d="$x" 'BEGIN { printf "%.1f\n", d * 1440 * (100 - s) / 100 }' ;;
  burn)      awk -v s="$slo" -v e="$x" 'BEGIN { printf "%.1f\n", e / ((100 - s) / 100) }' ;;
  remaining) awk -v s="$slo" -v v="$x" 'BEGIN { printf "%.1f\n", (v - s) / (100 - s) * 100 }' ;;
  *) echo "unknown command $cmd" >&2; exit 2 ;;
esac
SH
chmod +x /home/labuser/work/day-75/slo.sh
