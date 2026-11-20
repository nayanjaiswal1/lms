D=/home/labuser/work/day-87
gitleaks detect --source "$D/.orig/shop" --no-banner --report-format json --report-path "$D/leaks.json" >/dev/null 2>&1 || true
