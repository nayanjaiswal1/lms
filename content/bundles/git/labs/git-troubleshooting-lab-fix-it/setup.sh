umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
w=/home/labuser/work/fixit; s=/home/labuser/srv/git
rm -rf $w $s/fixit.git
mkdir -p $s $w && git init -q --bare $s/fixit.git
git --git-dir=$s/fixit.git symbolic-ref HEAD refs/heads/main
cd $w && git init -q
M() { git add -A; GIT_AUTHOR_NAME="Lab Student" GIT_AUTHOR_EMAIL=student@lab.local GIT_COMMITTER_NAME="Lab Student" GIT_COMMITTER_EMAIL=student@lab.local GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Fixit" > README.md; echo "notes" > notes.txt; M 2024-11-01 "Initial app"
echo "port=8080" > settings.txt; echo "API_KEY=abc123" > .env; M 2024-11-02 "Add settings"
git remote add origin $s/fixit.git && git push -q -u origin main 2>/dev/null
git switch -q -c feature/export
echo "id,total" > export.csv; M 2024-11-03 "Add CSV export"
git switch -q main
git branch -q -D feature/export
echo "Report" > report.txt; M 2024-11-04 "Add report header"
echo "Total: 42" >> report.txt; M 2024-11-05 "Add report totals"
echo "half-finished idea" >> notes.txt
git stash push -q -m "idea"
git stash drop -q
