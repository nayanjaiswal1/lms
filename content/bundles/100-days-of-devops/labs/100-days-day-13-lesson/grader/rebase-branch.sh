#!/bin/bash
R=/home/labuser/work/day-13/site
g() { git -C "$R" "$@"; }
b=$(g rev-parse refs/heads/feature/b 2>/dev/null) || exit 1
[ "$b" != 0bcb772e7d0f2682d046188a7711fcaacfa85f68 ] || exit 1
[ "$(g rev-list --count refs/heads/main..refs/heads/feature/b)" = 2 ] || exit 1
[ -z "$(g rev-list --merges refs/heads/main..refs/heads/feature/b)" ] || exit 1
[ "$(g merge-base refs/heads/main refs/heads/feature/b)" = "$(g rev-parse "$b~2")" ] || exit 1
[ "$(g log -2 --format=%s "$b" | tr '\n' '|')" = "Add RSS feed|Add blog|" ] || exit 1
g cat-file -e "$b:blog.html" && g cat-file -e "$b:rss.xml" || exit 1
g cat-file -e "$b:contact.html" && g cat-file -e "$b:about.html"
