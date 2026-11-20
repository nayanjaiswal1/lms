#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-49
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo report-lab "$D/report-lab" >/dev/null
  cd "$D/report-lab"
  mkdir -p src tests
  printf '#!/bin/bash\necho "report-lab app"\n' > src/app.sh
  printf 'readme\n' > src/README.txt
  cat > tests/run.sh <<'EOF'
#!/bin/bash
# ./tests/run.sh SUITE  -> writes report/SUITE.xml (JUnit style), exits 1 when a test failed.
suite=${1:?usage: run.sh SUITE}
cd "$(dirname "$0")/.." || exit 1
mkdir -p report
case "$suite" in unit) fails=1;; *) fails=0;; esac
{
  echo '<?xml version="1.0"?>'
  echo "<testsuite name=\"$suite\" tests=\"3\" failures=\"$fails\">"
  echo "  <testcase name=\"adds\"/>"
  echo "  <testcase name=\"subtracts\"/>"
  if [ "$fails" = 1 ]; then echo "  <testcase name=\"divides\"><failure message=\"division by zero\"/></testcase>"; else echo "  <testcase name=\"divides\"/>"; fi
  echo "</testsuite>"
} > "report/$suite.xml"
echo "$suite: 3 tests, $fails failed"
[ "$fails" = 0 ]
EOF
  chmod +x tests/run.sh
  printf 'report/\ndist/\n' > .gitignore
  git add -A && git commit -qm "initial: app and report-writing test runner" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  echo "Your repository is in report-lab/. The 'unit' suite always fails (on purpose); 'integration' passes. Artifacts of a run are kept under ~/.ci/artifacts/<run id>/<name>/ in this lab." > "$D/README.txt"
  touch "$D/.seeded"
fi
