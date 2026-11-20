f=/home/labuser/work/units/brewbot-backup.timer
grep -q '^\[Timer\]' $f && grep -Eq '^OnCalendar=(\*-\*-\* )?0?2:30(:00)?$' $f &&
grep -Eiq '^Persistent=(true|yes)$' $f &&
grep -q '^\[Install\]' $f && grep -q '^WantedBy=timers.target$' $f
