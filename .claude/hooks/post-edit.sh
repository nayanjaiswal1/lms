#!/bin/bash
# Runs after every Write/Edit tool call.
# Checks file type and runs the appropriate validator so Claude self-corrects immediately.
# Output is deduped and trimmed so a noisy/repetitive tool doesn't burn tokens.

input=$(cat)
file=$(echo "$input" | python3 -c "
import sys, json
try:
    d = json.load(sys.stdin)
    print(d.get('tool_input', {}).get('file_path', ''))
except:
    print('')
" 2>/dev/null)

if [[ -z "$file" ]]; then
  exit 0
fi

# Cap CPU use of local checks (override: MF_CPUS=8). Go honours GOMAXPROCS; bun/tsc are single-process.
export GOMAXPROCS="${MF_CPUS:-2}"

REPO_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
BACKEND_DIR="$(dirname "$0")/../../backend"
FRONTEND_DIR="$(dirname "$0")/../../frontend"

# Collapses repeated identical lines (order-preserving) and caps total length —
# a tool that repeats the same warning per package/file shouldn't cost tokens
# once for every repetition.
condense() {
  awk '!seen[$0]++' | head -30
}

# Shows full diagnostics for the edited file only; errors elsewhere (other WIP
# files) collapse into one count line so they don't repeat on every edit.
scoped() {
  local base out
  base=$(basename "$file")
  out=$(cat)
  printf '%s\n' "$out" | grep -F "$base" | condense
  local other
  other=$(printf '%s\n' "$out" | grep -E '\.(go|tsx?):[0-9]+' | grep -vcF "$base")
  if [[ "$other" -gt 0 ]]; then echo "(+$other diagnostics in other files, not shown)"; fi
}

if [[ "$file" == *.go ]]; then
  cd "$BACKEND_DIR" 2>/dev/null || exit 0
  # Vet only the edited package, not the whole module.
  # pwd -W gives the C:/ form on Git Bash so it matches the tool's Windows path.
  root=$(pwd -W 2>/dev/null || pwd)
  pkg=$(dirname "$(printf '%s' "$file" | tr '\\' /)"); pkg="${pkg#"$root"/}"
  go vet -p "$GOMAXPROCS" "./$pkg" 2>&1 | scoped
elif [[ "$file" == *.ts ]] || [[ "$file" == *.tsx ]]; then
  cd "$FRONTEND_DIR" 2>/dev/null || exit 0
  bun x tsc --noEmit 2>&1 | scoped
  # eslint accepts an absolute path directly, so no relative-path conversion needed.
  # boundaries/dependencies legacy-selector warning is repo-wide config noise,
  # unrelated to the edited file — drop it before condensing the real output.
  bun x eslint "$file" 2>&1 | grep -v '^\[boundaries\]\|legacy selector syntax\|migration-guides' | condense
fi

# Keep docs/index/ (the code map agents read first) in step with routes, files and exports; CI checks it too.
case "$(printf '%s' "$file" | tr '\\' /)" in
  */backend/internal/*.go|*/backend/cmd/*.go|*/backend/db/migrations/*.sql|*/frontend/app/*|*/frontend/components/*|*/frontend/lib/*|*/frontend/hooks/*)
    python3 "$REPO_ROOT/scripts/gen-code-index.py" >/dev/null 2>&1 || echo "code index: regeneration failed; run make code-index"
    ;;
esac
