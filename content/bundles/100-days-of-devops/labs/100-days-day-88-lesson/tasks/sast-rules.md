Static analysis (SAST) finds risky code patterns without running it. Write the file `/home/labuser/work/day-88/rules/mine.yml` with three semgrep rules for Python, using exactly these ids:

- `no-shell-true`: any `subprocess` function called with `shell=True`
- `unsafe-yaml-load`: `yaml.load(x)` with no loader, or with `yaml.Loader` or `yaml.UnsafeLoader`. `yaml.safe_load` and `Loader=yaml.SafeLoader` are fine.
- `weak-hash`: calls to `hashlib.md5` or `hashlib.sha1` (any arguments)

Each rule needs `id`, `languages`, `severity`, `message` and a pattern. The check runs your rules over code you have not seen: it must flag every bad line and nothing else.
