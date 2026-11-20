umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/blog /home/labuser/srv/git
mkdir -p /home/labuser/srv/git /home/labuser/work/blog && cd /home/labuser/work/blog
git init -q
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
printf '# My Blog\nWelcome\n' > index.md
echo 'body{}' > style.css
M 2024-04-01 "Initial blog"
echo about > about.md; M 2024-04-02 "Add about page"
git switch -q -c feature/comments
echo comments > comments.md; M 2024-04-03 "Add comments page"
echo form >> comments.md; M 2024-04-04 "Add comment form"
git switch -q main
git switch -q -c feature/title
printf '# The Blog\nWelcome\n' > index.md; M 2024-04-05 "Rename blog title"
git switch -q main
echo footer > footer.md; M 2024-04-06 "Add footer"
printf '# Dev Blog\nWelcome\n' > index.md; M 2024-04-07 "Rename title to Dev Blog"
git switch -q -c feature/profile
printf '# Proflie\nname: TBD\n' > profile.md; M 2024-04-08 "wip: profile skeleton"
echo avatar.png > avatar.md; M 2024-04-09 "wip: add avatar"
printf '# Profile\nname: TBD\n' > profile.md; M 2024-04-10 "fix typo in profile"
echo 'bio: hello' >> profile.md; M 2024-04-11 "wip: bio"
git switch -q main
git init -q --bare /home/labuser/srv/git/blog.git
git remote add origin /home/labuser/srv/git/blog.git
git push -q origin main feature/profile
git branch -q --set-upstream-to=origin/main main
git branch -q --set-upstream-to=origin/feature/profile feature/profile
chmod -R a+rwX /home/labuser/work/blog /home/labuser/srv/git
