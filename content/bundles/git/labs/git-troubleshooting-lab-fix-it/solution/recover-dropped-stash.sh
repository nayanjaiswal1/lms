cd ~/work/fixit
h=$(git fsck --no-reflogs --unreachable 2>/dev/null | awk '/commit/ {print $3}' | while read c; do [ "$(git log -1 --format=%s "$c")" = "On main: idea" ] && echo "$c"; done | head -1)
git stash apply "$h"