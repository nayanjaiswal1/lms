cd ~/work/blog
git switch feature/profile
h() { git log --format=%h --grep="$1" main..feature/profile; }
printf 'pick %s\nfixup %s\nfixup %s\npick %s\n' "$(h 'wip: profile skeleton')" "$(h 'fix typo')" "$(h 'wip: bio')" "$(h 'wip: add avatar')" > /tmp/todo
GIT_SEQUENCE_EDITOR='cp /tmp/todo' git rebase -i main
