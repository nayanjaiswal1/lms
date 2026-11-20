f=/home/labuser/work/audit/sshd_config.d/10-hardening.conf
grep -Eiq '^\s*PasswordAuthentication\s+no\s*$' $f &&
grep -Eiq '^\s*PermitRootLogin\s+no\s*$' $f &&
grep -Eiq '^\s*MaxAuthTries\s+3\s*$' $f
