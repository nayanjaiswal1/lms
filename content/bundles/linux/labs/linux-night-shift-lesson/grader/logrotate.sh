f=/home/labuser/work/logrotate/brewbot
grep -q '^/var/log/brewbot/\*\.log *{' $f && grep -qw daily $f && grep -Eq '^\s*rotate\s+7\s*$' $f &&
grep -Eq '^\s*compress\s*$' $f && grep -qw missingok $f && grep -qw notifempty $f && grep -q '^}' $f
