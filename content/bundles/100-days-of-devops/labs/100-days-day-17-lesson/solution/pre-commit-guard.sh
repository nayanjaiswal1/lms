cd /home/labuser/work/day-17/svc
git config --local --unset core.hooksPath 2>/dev/null || true
cat > .git/hooks/pre-commit <<'HOOK'
#!/bin/bash
if git diff --cached -U0 | grep '^+' | grep -v '^+++' | grep -q 'DEBUG_TRAC[E]'; then
  echo "pre-commit: remove the debug marker before committing" >&2
  exit 1
fi
exit 0
HOOK
chmod +x .git/hooks/pre-commit
