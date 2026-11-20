#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-23
mkdir -p "$D/svc" "$D/py/tests" "$D/stages/tests"
if [ ! -e "$D/.seeded" ]; then
  # svc: a "compiled" service. compile.py is the stand-in for a compiler (go build, cargo build ...):
  # it bakes message.txt into one self-contained executable. The lab has no internet for real toolchains.
  echo "hello from the compiled service" > "$D/svc/message.txt"
  cat > "$D/svc/compile.py" <<'EOT'
"""Stand-in for a compiler: bakes message.txt into one executable script."""
import os
import re
import sys

SERVER = (
    "#!/bin/sh\n"
    "while true; do\n"
    "  printf 'HTTP/1.1 200 OK\\r\\nContent-Length: {n}\\r\\nConnection: close\\r\\n\\r\\n{m}' | nc -l -p 8080 >/dev/null\n"
    "done\n"
)

out_dir = sys.argv[1]
message = open("message.txt").read().strip()
if not re.fullmatch(r"[A-Za-z0-9 ._-]+", message):
    sys.exit("message.txt: use only letters, digits, space, dot, dash and underscore")
os.makedirs(out_dir, exist_ok=True)
path = os.path.join(out_dir, "app")
with open(path, "w") as f:
    f.write(SERVER.format(n=len(message), m=message))
os.chmod(path, 0o755)
EOT
  cat > "$D/svc/Dockerfile" <<'EOT'
FROM python:3.12-alpine
WORKDIR /src
COPY . .
RUN python compile.py /out
EXPOSE 8080
CMD ["/out/app"]
EOT
  # py: copies everything before installing
  printf '# This lab has no internet, so the app uses only the standard library.\n# Third-party packages would be listed here, one per line.\n' > "$D/py/requirements.txt"
  echo "hello from py" > "$D/py/greeting.txt"
  printf 'import os\n\nHERE = os.path.dirname(os.path.abspath(__file__))\nprint(open(os.path.join(HERE, "greeting.txt")).read().strip())\n' > "$D/py/app.py"
  echo "docs" > "$D/py/README.md"
  printf 'import unittest\n\n\nclass Smoke(unittest.TestCase):\n    def test_ok(self):\n        self.assertTrue(True)\n' > "$D/py/tests/test_app.py"
  cat > "$D/py/Dockerfile" <<'EOT'
FROM python:3.12-alpine
WORKDIR /app
COPY . .
RUN pip install --no-cache-dir -r requirements.txt
CMD ["python", "app.py"]
EOT
  # stages: the runtime stage inherits from the test stage
  cp "$D/py/requirements.txt" "$D/stages/"
  printf 'def greeting():\n    return "stages app running"\n\n\nif __name__ == "__main__":\n    print(greeting())\n' > "$D/stages/app.py"
  printf 'import unittest\n\nimport app\n\n\nclass Greeting(unittest.TestCase):\n    def test_greeting(self):\n        self.assertEqual(app.greeting(), "stages app running")\n' > "$D/stages/tests/test_app.py"
  cat > "$D/stages/Dockerfile" <<'EOT'
FROM python:3.12-alpine AS deps
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

FROM deps AS test
COPY . .
RUN python -m unittest discover -s tests

FROM test AS runtime
CMD ["python", "app.py"]
EOT
  echo "Build with docker build. Only python:3.12-alpine, alpine:3.20 and busybox:1.36 are available here (no internet)." > "$D/README.txt"
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
