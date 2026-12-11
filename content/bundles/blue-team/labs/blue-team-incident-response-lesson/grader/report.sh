f=/home/labuser/work/answers/ir-report.md; for h in Detection Containment Eradication Recovery 'Lessons learned'; do grep -Eiq "^#+ *$h" $f || exit 1; done; grep -q 45.77.10.9 $f
