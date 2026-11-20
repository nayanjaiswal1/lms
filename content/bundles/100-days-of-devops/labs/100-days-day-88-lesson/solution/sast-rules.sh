D=/home/labuser/work/day-88
mkdir -p "$D/rules"
cat > "$D/rules/mine.yml" <<'EOT'
rules:
  - id: no-shell-true
    languages: [python]
    severity: ERROR
    message: shell=True
    pattern: subprocess.$F(..., shell=True, ...)
  - id: unsafe-yaml-load
    languages: [python]
    severity: ERROR
    message: yaml.load
    pattern-either:
      - pattern: yaml.load($X)
      - pattern: yaml.load($X, Loader=yaml.Loader)
      - pattern: yaml.load($X, Loader=yaml.UnsafeLoader)
  - id: weak-hash
    languages: [python]
    severity: WARNING
    message: weak hash
    pattern-either:
      - pattern: hashlib.md5(...)
      - pattern: hashlib.sha1(...)
EOT
