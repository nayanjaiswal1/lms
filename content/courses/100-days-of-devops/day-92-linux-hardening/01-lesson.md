---
kind: lesson
id_key: 100-days/day-92/lesson
course: 100-days-of-devops
section: day-92-linux-hardening
section_title: "Day 92: Linux hardening and audit"
section_position: 110
title: "Day 92: Audit permissions, harden sshd and check a host against a benchmark"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sec:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-92
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      mkdir -p "$D/srv/app/conf" "$D/srv/app/bin" "$D/srv/tmp-share" "$D/srv/data/uploads" "$D/host/web01"
      echo "db_password=changeme" > "$D/srv/app/conf/db.ini";            chmod 666 "$D/srv/app/conf/db.ini"
      printf '#!/bin/sh\necho backup\n' > "$D/srv/app/bin/backup.sh";     chmod 4755 "$D/srv/app/bin/backup.sh"
      printf '#!/bin/sh\necho run\n' > "$D/srv/app/bin/run.sh";           chmod 755 "$D/srv/app/bin/run.sh"
      printf 'notes\n' > "$D/srv/data/report final.txt";                  chmod 646 "$D/srv/data/report final.txt"
      printf 'x\n' > "$D/srv/data/readme.txt";                            chmod 644 "$D/srv/data/readme.txt"
      chmod 777 "$D/srv/tmp-share"; chmod 1777 "$D/srv/data/uploads"
      ln -s ../conf/db.ini "$D/srv/app/bin/db-link"
      ssh-keygen -q -t ed25519 -N '' -f "$D/ssh_host_ed25519_key"
      cat > "$D/sshd_config" <<EOT
    Port 22
    HostKey $D/ssh_host_ed25519_key
    UsePAM no
    PermitRootLogin yes
    PasswordAuthentication yes
    PermitEmptyPasswords yes
    PubkeyAuthentication yes
    X11Forwarding yes
    MaxAuthTries 10
    LoginGraceTime 2m
    AllowAgentForwarding yes
    AllowTcpForwarding yes
    ClientAliveInterval 0
    Ciphers aes128-cbc,3des-cbc,aes256-ctr
    MACs hmac-md5,hmac-sha2-256
    Subsystem sftp /usr/lib/openssh/sftp-server

    Match User deploy
        PasswordAuthentication yes
        PermitRootLogin yes
    EOT
      cat > "$D/host/web01/sysctl.conf" <<'EOT'
    # kernel settings for web01
    kernel.randomize_va_space = 0
    net.ipv4.ip_forward = 1
    net.ipv4.conf.all.rp_filter = 0
    #net.ipv4.tcp_syncookies = 1
    net.ipv4.conf.all.accept_redirects=1
    EOT
      cat > "$D/host/web01/login.defs" <<'EOT'
    # password aging
    PASS_MAX_DAYS   99999
    PASS_MIN_DAYS   0
    PASS_WARN_AGE   7
    UMASK           022
    ENCRYPT_METHOD  MD5
    EOT
      cp -a "$D/sshd_config" "$D/.orig/sshd_config"
      cat > "$D/README.txt" <<'EOT'
    Day 92: Linux hardening without root.
      srv/            a tree to audit for risky permissions
      sshd_config     a weak SSH daemon configuration (test: sshd -T -f sshd_config)
      host/web01/     sample sysctl.conf and login.defs to check
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: audit-perms
    title: Write a permissions audit script
    points: 30
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-92/audit-perms.sh`. Given a directory, it prints one line for each risky item below it, sorted, with the path relative to that directory:

      - `WORLD-WRITABLE <path>` for a regular file that anyone can write (the "other" write bit)
      - `SETUID <path>` for a regular file with the setuid bit
      - `WORLD-WRITABLE-DIR <path>` for a directory that anyone can write **and** that has no sticky bit

      A file can appear under two labels. Do not follow or report symbolic links, and file names may contain spaces. The tree `srv/` is there to try it on; the check runs your script on directories you have not seen.
    verification_script: |
      D=/home/labuser/work/day-92
      S="$D/audit-perms.sh"
      [ -f "$S" ] || { echo "audit-perms.sh not found in $D"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cat > "$T/gen.py" <<'PY'
      import os, random, sys
      root, seed = sys.argv[1], int(sys.argv[2])
      r = random.Random(seed)
      names = ["app", "conf", "bin", "data", "logs", "ssl", "cache", "my docs", "run", "tmp"]
      files = ["a.conf", "b.sh", "key.pem", "notes txt", "x.log", "run.sh", "id_rsa", "db.ini", "report v2.txt", "token"]
      modes = [0o644, 0o640, 0o600, 0o755, 0o666, 0o646, 0o777, 0o4755, 0o4711, 0o4777, 0o2755, 0o664, 0o660]
      dmodes = [0o755, 0o750, 0o777, 0o1777, 0o775, 0o757, 0o700, 0o2775]
      os.makedirs(root, exist_ok=True)
      dirs = [root]
      for _ in range(r.randint(4, 7)):
          p = os.path.join(r.choice(dirs), r.choice(names) + str(r.randint(0, 9)))
          os.makedirs(p, exist_ok=True); dirs.append(p)
      for d in dirs:
          for _ in range(r.randint(2, 5)):
              p = os.path.join(d, r.choice(files) + str(r.randint(0, 99)))
              open(p, "w").write("x")
              os.chmod(p, r.choice(modes))
          if r.random() < 0.4:
              os.symlink("/etc/hostname", os.path.join(d, "link%d" % r.randint(0, 9))) if not os.path.lexists(os.path.join(d, "link0")) else None
      for d in dirs[1:]:
          os.chmod(d, r.choice(dmodes))
      os.chmod(root, 0o755)
      PY
      cat > "$T/ref.py" <<'PY'
      import os, stat, sys
      root = sys.argv[1]
      out = []
      for dp, dn, fn in os.walk(root):
          for n in fn:
              p = os.path.join(dp, n); st = os.lstat(p)
              if not stat.S_ISREG(st.st_mode): continue
              rel = os.path.relpath(p, root)
              if st.st_mode & 0o002: out.append("WORLD-WRITABLE " + rel)
              if st.st_mode & 0o4000: out.append("SETUID " + rel)
          for n in dn:
              p = os.path.join(dp, n); st = os.lstat(p)
              if stat.S_ISDIR(st.st_mode) and st.st_mode & 0o002 and not st.st_mode & 0o1000:
                  out.append("WORLD-WRITABLE-DIR " + os.path.relpath(p, root))
      for l in sorted(out): print(l)
      PY
      for seed in 11 12 13; do
        python3 "$T/gen.py" "$T/t$seed" $seed
        python3 "$T/ref.py" "$T/t$seed" > "$T/want"
        ( cd /tmp && timeout 5 bash "$S" "$T/t$seed" > "$T/got" 2>"$T/err" ) || true
        LC_ALL=C sort "$T/got" > "$T/got.s"
        if ! cmp -s "$T/want" "$T/got.s"; then
          echo "audit-perms.sh gave a wrong report for a directory it has not seen (seed $seed):"
          diff "$T/want" "$T/got.s" | head -6 | sed 's/^</  missing: /; s/^>/  extra:   /'
          exit 1
        fi
      done
    hint_context: |
      Hint 1: `find` can test permissions: `-perm -0002` means "the other-write bit is set", `-perm -4000` the setuid bit, `-perm -1000` the sticky bit. `-type f` skips directories and symlinks.
      Hint 2: `-printf '%P\n'` prints the path relative to the starting directory. Start `find` inside the directory (`cd "$1"`) so paths are relative; use `! -perm -1000` for "no sticky bit".
      Hint 3: Run three `find` commands in a group and pipe the output through `LC_ALL=C sort`. Quote `"$1"` so a path with spaces works.
    explanation_context: |
      Permissions are the first line of defence on a host. A world-writable file can be changed by any local user (or any compromised process), a setuid program runs with its owner's rights (usually root), so a flaw in it becomes privilege escalation, and a world-writable directory without the sticky bit lets users delete each other's files (`/tmp` has the sticky bit for exactly this reason). Auditing for these is cheap and repeatable, which is why compliance tools do it first. Symbolic links always show mode 777 and are skipped: what matters is the permission of what they point at.
    solution_script: |
      cat > /home/labuser/work/day-92/audit-perms.sh <<'EOT'
      #!/bin/bash
      # usage: audit-perms.sh DIR : print risky permissions found under DIR
      d=${1:?usage: audit-perms.sh DIR}
      cd "$d" || exit 1
      {
        find . -type f -perm -0002 -printf 'WORLD-WRITABLE %P\n'
        find . -type f -perm -4000 -printf 'SETUID %P\n'
        find . -type d -perm -0002 ! -perm -1000 -printf 'WORLD-WRITABLE-DIR %P\n'
      } | LC_ALL=C sort
      EOT
      chmod 755 /home/labuser/work/day-92/audit-perms.sh
  - id_key: sshd
    title: Harden the SSH daemon configuration
    points: 35
    is_stateful: true
    description: |
      `sshd_config` in the lab folder is a typical weak configuration. Edit it, keeping the `HostKey` line, until the effective settings reported by `sshd -T -f sshd_config` show:

      - no root login, no password authentication, no empty passwords, public keys on, no X11 forwarding and no agent forwarding
      - at most 3 authentication attempts, a login grace time of at most 60 seconds
      - idle sessions are dropped: `ClientAliveInterval` between 1 and 300 and `ClientAliveCountMax` between 1 and 3
      - only a named group or users may log in (`AllowGroups` or `AllowUsers`)
      - no CBC or 3DES ciphers and no MD5 or other weak MACs

      Careful: a `Match` block at the end overrides the global settings for one user. The check also asks sshd for the settings that apply to the user `deploy` (`sshd -T -C user=deploy,host=h,addr=203.0.113.9 -f sshd_config`).
    verification_script: |
      D=/home/labuser/work/day-92
      C="$D/sshd_config"
      [ -f "$C" ] || { echo "sshd_config not found"; exit 1; }
      cmp -s "$C" "$D/.orig/sshd_config" && { echo "sshd_config is still the original"; exit 1; }
      grep -qE '^\s*HostKey' "$C" || { echo "keep the HostKey line"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      python3 - <<'PY' "$C" "$T" || exit 1
      import subprocess, sys
      cfg, T = sys.argv[1], sys.argv[2]
      def eff(user):
          args = ["/usr/sbin/sshd", "-T", "-f", cfg] + (["-C", "user=%s,host=h.example,addr=203.0.113.9" % user] if user else [])
          r = subprocess.run(args, capture_output=True, text=True)
          if r.returncode != 0:
              print("sshd rejects the file: " + r.stderr.strip().splitlines()[0]); sys.exit(1)
          d = {}
          for l in r.stdout.splitlines():
              k, _, v = l.partition(" "); d[k] = v
          return d
      want = {"permitrootlogin": ["no"], "passwordauthentication": ["no"], "permitemptypasswords": ["no"], "pubkeyauthentication": ["yes"],
              "x11forwarding": ["no"], "allowagentforwarding": ["no"]}
      for user in (None, "deploy", "alice"):
          d = eff(user); who = ("for user " + user) if user else "by default"
          for k, v in want.items():
              if d.get(k) not in v:
                  print("%s is %r %s, expected %s" % (k, d.get(k), who, v[0])); sys.exit(1)
      d = eff(None)
      if int(d["maxauthtries"]) > 3: print("maxauthtries must be 3 or less"); sys.exit(1)
      if int(d["logingracetime"]) > 60: print("logingracetime must be 60 seconds or less"); sys.exit(1)
      if not (0 < int(d["clientaliveinterval"]) <= 300): print("clientaliveinterval must be between 1 and 300"); sys.exit(1)
      if not (0 < int(d["clientalivecountmax"]) <= 3): print("clientalivecountmax must be between 1 and 3"); sys.exit(1)
      if d.get("allowusers", "") == "" and d.get("allowgroups", "") == "": print("restrict who may log in with AllowUsers or AllowGroups"); sys.exit(1)
      for k in ("ciphers", "macs"):
          for bad in ("cbc", "3des", "md5", "arcfour", "-96"):
              if bad in d[k]: print("%s still allows a weak algorithm (%s)" % (k, bad)); sys.exit(1)
      PY
    hint_context: |
      Hint 1: `sshd -T -f sshd_config` prints the settings sshd would really use, after parsing the file. Add `-C user=deploy,host=h,addr=203.0.113.9` to evaluate `Match` blocks for a connection.
      Hint 2: In `sshd_config` the first value found for a keyword wins, so fix the existing lines instead of adding a second one later. Remove or correct the `Match User deploy` lines that re-enable passwords and root login.
      Hint 3: `Ciphers aes256-ctr,chacha20-poly1305@openssh.com`, `MACs hmac-sha2-256,hmac-sha2-512`, `AllowGroups ssh-users`, `MaxAuthTries 3`, `LoginGraceTime 30`, `ClientAliveInterval 300`, `ClientAliveCountMax 2`.
    explanation_context: |
      SSH is usually the only door into a server, so its configuration is the most attacked setting on the host. Keys instead of passwords remove guessing attacks, no root login forces an audit trail per person and a second step to become root, and a short grace time with few attempts shrinks the window for brute force. `AllowGroups` is an allow-list: a new account does not get shell access by accident. Reading the effective configuration with `sshd -T` instead of trusting the file avoids surprises such as a `Match` block silently undoing a global setting, or duplicated keywords where the first one wins.
    solution_script: |
      D=/home/labuser/work/day-92
      cat > "$D/sshd_config" <<EOT
      Port 22
      HostKey $D/ssh_host_ed25519_key
      UsePAM no
      PermitRootLogin no
      PasswordAuthentication no
      PermitEmptyPasswords no
      PubkeyAuthentication yes
      X11Forwarding no
      MaxAuthTries 3
      LoginGraceTime 30
      AllowAgentForwarding no
      AllowTcpForwarding no
      ClientAliveInterval 300
      ClientAliveCountMax 2
      AllowGroups ssh-users
      Ciphers aes256-ctr,chacha20-poly1305@openssh.com
      MACs hmac-sha2-256,hmac-sha2-512
      Subsystem sftp /usr/lib/openssh/sftp-server

      Match User deploy
          AllowTcpForwarding no
      EOT
  - id_key: bench-check
    title: Write a benchmark checker
    points: 35
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-92/check.sh DIR`. It reads `DIR/sysctl.conf` and `DIR/login.defs` and prints `FAIL <name>` (sorted) for every setting that does not meet this benchmark, and exits 1 if anything failed, else 0 with no output.

      `sysctl.conf` (lines `key = value`; `#` and `;` start comments; if a key appears twice the last one wins; a missing key fails):
      `kernel.randomize_va_space` = 2, `net.ipv4.conf.all.rp_filter` = 1, `net.ipv4.conf.all.accept_redirects` = 0, `net.ipv4.ip_forward` = 0, `net.ipv4.tcp_syncookies` = 1, `fs.suid_dumpable` = 0.

      `login.defs` (lines `NAME value`, last one wins, `#` comments, a missing name fails): `PASS_MAX_DAYS` at most 90, `PASS_MIN_DAYS` at least 1, `PASS_WARN_AGE` at least 7, `UMASK` at least as strict as 027 (it must contain all the bits of 027), `ENCRYPT_METHOD` is `SHA512` or `YESCRYPT`.

      Try it on `host/web01`. The check runs your script on eight generated hosts with spacing, comments and duplicates.
    verification_script: |
      D=/home/labuser/work/day-92
      S="$D/check.sh"
      [ -f "$S" ] || { echo "check.sh not found in $D"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cat > "$T/genb.py" <<'PY'
      import random, sys, os
      root, seed = sys.argv[1], int(sys.argv[2])
      r = random.Random(seed)
      os.makedirs(root, exist_ok=True)
      sy = [("kernel.randomize_va_space", ["2", "2", "1", "0"]), ("net.ipv4.conf.all.rp_filter", ["1", "1", "0", "2"]), ("net.ipv4.conf.all.accept_redirects", ["0", "0", "1"]),
            ("net.ipv4.ip_forward", ["0", "0", "1"]), ("net.ipv4.tcp_syncookies", ["1", "1", "0"]), ("fs.suid_dumpable", ["0", "0", "2", "1"])]
      lines = ["# generated"]
      for k, vals in sy:
          if r.random() < 0.12: continue
          v = r.choice(vals); sp = r.choice(["", " "])
          lines.append("%s%s=%s%s" % (k, sp, sp, v))
          if r.random() < 0.2: lines.append("%s = %s" % (k, r.choice(vals)))      # duplicate: last wins
          if r.random() < 0.2: lines.append("#" + k + " = " + r.choice(vals))     # commented out: ignored
          if r.random() < 0.1: lines.append("; " + k + " = " + r.choice(vals))
      r.shuffle(lines)
      open(root + "/sysctl.conf", "w").write("\n".join(lines) + "\n")
      ld = ["# login.defs"]
      for k, vals in (("PASS_MAX_DAYS", ["90", "60", "99999", "180", "91"]), ("PASS_MIN_DAYS", ["1", "7", "0"]), ("PASS_WARN_AGE", ["7", "14", "5", "0"]),
                      ("UMASK", ["027", "077", "022", "037", "002"]), ("ENCRYPT_METHOD", ["SHA512", "YESCRYPT", "MD5", "SHA256", "DES"])):
          if r.random() < 0.1: continue
          ld.append("%s%s%s" % (k, r.choice(["\t", "   ", " "]), r.choice(vals)))
          if r.random() < 0.15: ld.append("%s %s" % (k, r.choice(vals)))
          if r.random() < 0.15: ld.append("#%s %s" % (k, r.choice(vals)))
      open(root + "/login.defs", "w").write("\n".join(ld) + "\n")
      PY
      cat > "$T/ref.py" <<'PY'
      import os, re, sys
      d = sys.argv[1]
      def sysctl(p):
          v = {}
          for l in open(p):
              l = l.split("#")[0].split(";")[0].strip()
              if "=" in l:
                  k, _, x = l.partition("="); v[k.strip()] = x.strip()
          return v
      def defs(p):
          v = {}
          for l in open(p):
              l = l.split("#")[0].strip()
              parts = l.split(None, 1)
              if len(parts) == 2: v[parts[0]] = parts[1].strip()
          return v
      s, l = sysctl(d + "/sysctl.conf"), defs(d + "/login.defs")
      fail = []
      for k, want in (("kernel.randomize_va_space", "2"), ("net.ipv4.conf.all.rp_filter", "1"), ("net.ipv4.conf.all.accept_redirects", "0"),
                      ("net.ipv4.ip_forward", "0"), ("net.ipv4.tcp_syncookies", "1"), ("fs.suid_dumpable", "0")):
          if s.get(k) != want: fail.append(k)
      def num(k):
          try: return int(l[k])
          except Exception: return None
      if num("PASS_MAX_DAYS") is None or num("PASS_MAX_DAYS") > 90: fail.append("PASS_MAX_DAYS")
      if num("PASS_MIN_DAYS") is None or num("PASS_MIN_DAYS") < 1: fail.append("PASS_MIN_DAYS")
      if num("PASS_WARN_AGE") is None or num("PASS_WARN_AGE") < 7: fail.append("PASS_WARN_AGE")
      try:
          um = int(l["UMASK"], 8); ok = (um & 0o027) == 0o027
      except Exception: ok = False
      if not ok: fail.append("UMASK")
      if l.get("ENCRYPT_METHOD") not in ("SHA512", "YESCRYPT"): fail.append("ENCRYPT_METHOD")
      for k in sorted(fail): print("FAIL " + k)
      sys.exit(1 if fail else 0)
      PY
      for seed in 1 2 3 4 5 6 7 8; do
        python3 "$T/genb.py" "$T/h$seed" $seed
        python3 "$T/ref.py" "$T/h$seed" > "$T/want"; wrc=$?
        ( cd /tmp && timeout 5 bash "$S" "$T/h$seed" > "$T/got" 2>"$T/err" ); grc=$?
        [ $grc -gt 1 ] && grc=2
        LC_ALL=C sort "$T/got" > "$T/got.s"
        if ! cmp -s "$T/want" "$T/got.s"; then
          echo "check.sh printed a wrong report for a host it has not seen (seed $seed):"
          diff "$T/want" "$T/got.s" | head -6 | sed 's/^</  missing: /; s/^>/  extra:   /'
          exit 1
        fi
        if [ "$wrc" -ne "$grc" ]; then echo "check.sh must exit 1 when something fails and 0 when all is fine (got $grc, seed $seed)"; exit 1; fi
      done
    hint_context: |
      Hint 1: Parse each file once into a map of the last value per key (awk arrays work well), then compare the map to the rules. Remember to strip comments and whitespace before splitting on `=` or on blanks.
      Hint 2: Compare numbers as numbers (`PASS_MAX_DAYS` of `99999` fails, `60` passes). For `UMASK`, read it as octal; bit logic tells you whether it includes `027`.
      Hint 3: Print failures with `LC_ALL=C sort`, and set the exit code from whether anything was printed. Run your script on `host/web01` and compare with what you expect by hand.
    explanation_context: |
      This is what hardening benchmarks (CIS, STIG) and scanners such as OpenSCAP or Lynis are underneath: a list of settings, the expected values and a parser that is careful about the file format. Writing the checker yourself shows where it goes wrong in practice: comments, duplicate keys where the last one wins, a missing key that silently falls back to an insecure default, numbers compared as text. Run a check like this in CI against the config you generate (Ansible, golden images), not only against running hosts, so drift is caught before deployment.
    solution_script: |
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
---

Hardening means removing what attackers could use: loose permissions, powerful services left on, weak defaults. It is mostly unglamorous checks done consistently, so the useful skill is turning a benchmark into something you can run and repeat. Everything today works without root: you audit a directory, fix an SSH daemon configuration that you test with `sshd -T`, and write a checker for host settings.

## Permissions

Three permission patterns cause most local privilege problems. A file writable by everyone can be altered by any process on the host. A **setuid** file runs as its owner, so a setuid root program with a bug hands out root. A directory writable by everyone without the **sticky bit** lets any user rename or delete other people's files in it. `find` can search by permission bits, which is the basis of every audit script.

```bash
find srv -type f -perm -0002          # other-write bit set
find srv -type f -perm -4000          # setuid
find srv -type d -perm -0002 ! -perm -1000
```

[[lab-task:1]]

## Configuration that matters: sshd

Servers are most often reached over SSH, so its configuration is a prime target. Do not guess what a file means; ask the daemon. `sshd -T` parses the file, applies defaults and prints each effective setting, and `-C` adds the connection details so `Match` blocks are evaluated. It exits non-zero on a syntax error, which makes it usable in CI.

```bash
sshd -T -f sshd_config | grep -E 'permitrootlogin|passwordauthentication'
sshd -T -f sshd_config -C user=deploy,host=h,addr=203.0.113.9
```

[[lab-task:2]]

## Turning a benchmark into a check

A benchmark is a list of "setting X must be Y". Auditing at scale means a program that reads the files, applies the rules and prints a machine-readable result with a meaningful exit code. Be strict about parsing: comments, duplicate keys, spacing and missing keys all occur in real files, and a checker that handles only the tidy case reports false security.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d92-q1", "type": "mcq",
    "prompt": "Why does /tmp have mode 1777 (the sticky bit) and not just 777?",
    "options": [
      {"id": "a", "text": "With the sticky bit only the file's owner (or root) can delete or rename entries, so users sharing the directory cannot remove each other's files"},
      {"id": "b", "text": "The sticky bit makes files in it executable"},
      {"id": "c", "text": "It hides the directory from other users"},
      {"id": "d", "text": "It encrypts the files"}
    ],
    "correct": "a",
    "explanation": "Everyone needs to write in /tmp, but deleting is a separate right that the sticky bit restricts to the owner." },
  { "id": "d92-q2", "type": "mcq",
    "prompt": "Your sshd_config sets PasswordAuthentication no at the top, but a user can still log in with a password. What should you check first?",
    "options": [
      {"id": "a", "text": "A Match block later in the file, or an included file, that sets it back to yes for that user or address; confirm with sshd -T -C"},
      {"id": "b", "text": "Whether the server clock is correct"},
      {"id": "c", "text": "The size of the host key"},
      {"id": "d", "text": "Whether the file uses tabs"}
    ],
    "correct": "a",
    "explanation": "Match blocks override global settings for matching connections. Evaluating the connection with sshd -T -C shows what really applies." }
] }
```
