cd ~/work/blog
git switch feature/profile
printf '#!/bin/sh\nif grep -q avatar "$1"; then echo "Add profile avatar" > "$1"; else echo "Add profile page" > "$1"; fi\n' > /tmp/msg.sh
chmod +x /tmp/msg.sh
set -- $(git rev-list --reverse main..feature/profile)
printf 'reword %s\nreword %s\n' "$1" "$2" > /tmp/todo
GIT_SEQUENCE_EDITOR='cp /tmp/todo' GIT_EDITOR=/tmp/msg.sh git rebase -i main
