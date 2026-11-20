cat > /home/labuser/work/day-92/check.sh <<'EOT'
#!/bin/bash
# usage: check.sh DIR : check DIR/sysctl.conf and DIR/login.defs against the benchmark
d=${1:?usage: check.sh DIR}
{
awk -F= '
  { sub(/[#;].*/, ""); }
  NF >= 2 { k=$1; gsub(/[ \t]/, "", k); v=$2; gsub(/^[ \t]+|[ \t]+$/, "", v); s[k]=v }
  END {
    split("kernel.randomize_va_space=2 net.ipv4.conf.all.rp_filter=1 net.ipv4.conf.all.accept_redirects=0 net.ipv4.ip_forward=0 net.ipv4.tcp_syncookies=1 fs.suid_dumpable=0", w, " ")
    for (i in w) { split(w[i], kv, "="); if ((s[kv[1]] "") != (kv[2] "")) print "FAIL " kv[1] }
  }' "$d/sysctl.conf"
awk '
  { sub(/#.*/, ""); }
  NF >= 2 { k=$1; $1=""; sub(/^[ \t]+/, ""); l[k]=$0 }
  function num(x) { return (x ~ /^[0-9]+$/) ? x+0 : -1 }
  END {
    if (num(l["PASS_MAX_DAYS"]) < 0 || num(l["PASS_MAX_DAYS"]) > 90) print "FAIL PASS_MAX_DAYS"
    if (num(l["PASS_MIN_DAYS"]) < 1) print "FAIL PASS_MIN_DAYS"
    if (num(l["PASS_WARN_AGE"]) < 7) print "FAIL PASS_WARN_AGE"
    u = l["UMASK"]; ok = 0
    if (u ~ /^[0-7]+$/) { u = "000" u; g = substr(u, length(u) - 1, 1) + 0; o = substr(u, length(u), 1) + 0; ok = (g % 4 >= 2 && o == 7) }
    if (!ok) print "FAIL UMASK"
    if (l["ENCRYPT_METHOD"] != "SHA512" && l["ENCRYPT_METHOD"] != "YESCRYPT") print "FAIL ENCRYPT_METHOD"
  }' "$d/login.defs"
} | LC_ALL=C sort > /tmp/check.$$.out
cat /tmp/check.$$.out; r=1; [ -s /tmp/check.$$.out ] || r=0; rm -f /tmp/check.$$.out; exit $r
EOT
chmod 755 /home/labuser/work/day-92/check.sh