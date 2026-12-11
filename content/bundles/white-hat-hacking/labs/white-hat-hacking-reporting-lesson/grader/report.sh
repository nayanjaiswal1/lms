f=/home/labuser/work/answers/report.md; [ -f $f ] && grep -Eiq '^# +Executive Summary' $f &&
for k in F1 F2 F3; do grep -Eq "^## +.*$k" $f || exit 1; done &&
[ $(grep -Ec '^ *(\*\*)?Severity:' $f) -ge 3 ] && [ $(grep -Ec '^ *(\*\*)?Evidence:' $f) -ge 3 ] &&
[ $(grep -Ec '^ *(\*\*)?Impact:' $f) -ge 3 ] && [ $(grep -Ec '^ *(\*\*)?Remediation:' $f) -ge 3 ]
