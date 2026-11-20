cd /home/labuser/work/day-17/svc
git config --local --unset core.hooksPath 2>/dev/null || true
cat > .git/hooks/commit-msg <<'HOOK'
#!/bin/bash
if ! head -n1 "$1" | grep -Eq '^(feat|fix|docs|chore)(\([a-z0-9-]+\))?: .+'; then
  echo "commit-msg: use 'type: summary' with type feat|fix|docs|chore" >&2
  exit 1
fi
exit 0
HOOK
chmod +x .git/hooks/commit-msg
