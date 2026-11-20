#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-88
mkdir -p "$D/.orig" "$D/rules"
if [ ! -e "$D/.seeded" ]; then
  mkdir -p "$D/svc"
  cat > "$D/svc/tools.py" <<'EOT'
import subprocess


def file_size(name):
    """Size of a file in bytes, using the wc command."""
    out = subprocess.check_output("wc -c < " + name, shell=True)
    return int(out)
EOT
  cat > "$D/svc/config.py" <<'EOT'
import yaml


def load(path):
    with open(path) as fh:
        return yaml.load(fh)
EOT
  cat > "$D/svc/auth.py" <<'EOT'
import hashlib


def fingerprint(token):
    """Short stable id for a token."""
    return hashlib.md5(token.encode()).hexdigest()


def etag(data):
    return hashlib.sha1(data).hexdigest()
EOT
  cat > "$D/svc/test_svc.py" <<'EOT'
import hashlib, os, tempfile, unittest
import auth, config, tools


class Tests(unittest.TestCase):
    def test_size_with_space(self):
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, "a b.txt")
            open(p, "w").write("hello")
            self.assertEqual(tools.file_size(p), 5)

    def test_size_no_injection(self):
        with tempfile.TemporaryDirectory() as d:
            marker = os.path.join(d, "PWNED")
            with self.assertRaises(Exception):
                tools.file_size("nofile; touch " + marker)
            self.assertFalse(os.path.exists(marker))

    def test_config(self):
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, "c.yaml")
            open(p, "w").write("a: 1\nb: [x, y]\n")
            self.assertEqual(config.load(p), {"a": 1, "b": ["x", "y"]})

    def test_config_no_code_execution(self):
        with tempfile.TemporaryDirectory() as d:
            marker = os.path.join(d, "PWNED")
            p = os.path.join(d, "c.yaml")
            open(p, "w").write('x: !!python/object/apply:os.system ["touch %s"]\n' % marker)
            with self.assertRaises(Exception):
                config.load(p)
            self.assertFalse(os.path.exists(marker))

    def test_hashes(self):
        self.assertEqual(auth.fingerprint("tok"), hashlib.sha256(b"tok").hexdigest())
        self.assertEqual(auth.etag(b"data"), hashlib.sha256(b"data").hexdigest())


if __name__ == "__main__":
    unittest.main()
EOT
  printf 'Flask==1.0.2\nWerkzeug==0.14.1\necdsa==0.19.0\n' > "$D/svc/requirements.txt"
  cp -a "$D/svc" "$D/.orig/svc"
  cat > "$D/README.txt" <<'EOT'
Day 88: svc/ is a small service with tests (cd svc && python3 -m unittest).
Write your semgrep rules in rules/mine.yml. Semgrep must run offline:
  semgrep --config rules/mine.yml --metrics=off --disable-version-check svc
EOT
  touch "$D/.seeded"
fi
