Write `/home/labuser/work/day-92/check.sh DIR`. It reads `DIR/sysctl.conf` and `DIR/login.defs` and prints `FAIL <name>` (sorted) for every setting that does not meet this benchmark, and exits 1 if anything failed, else 0 with no output.

`sysctl.conf` (lines `key = value`; `#` and `;` start comments; if a key appears twice the last one wins; a missing key fails):
`kernel.randomize_va_space` = 2, `net.ipv4.conf.all.rp_filter` = 1, `net.ipv4.conf.all.accept_redirects` = 0, `net.ipv4.ip_forward` = 0, `net.ipv4.tcp_syncookies` = 1, `fs.suid_dumpable` = 0.

`login.defs` (lines `NAME value`, last one wins, `#` comments, a missing name fails): `PASS_MAX_DAYS` at most 90, `PASS_MIN_DAYS` at least 1, `PASS_WARN_AGE` at least 7, `UMASK` at least as strict as 027 (it must contain all the bits of 027), `ENCRYPT_METHOD` is `SHA512` or `YESCRYPT`.

Try it on `host/web01`. The check runs your script on eight generated hosts with spacing, comments and duplicates.
