cd ~/work/blog
git switch feature/title
git rebase main || true
printf '# The Dev Blog\nWelcome\n' > index.md
git add index.md
GIT_EDITOR=true git rebase --continue
