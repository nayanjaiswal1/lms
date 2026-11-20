umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/notes /home/labuser/work/first.txt
mkdir -p /home/labuser/work/notes && cd /home/labuser/work/notes
git init -q
export GIT_AUTHOR_DATE="2024-01-01T10:00:00+0000" GIT_COMMITTER_DATE="2024-01-01T10:00:00+0000"
echo "Quarterly report: revenue up 12 percent" > report.txt
git add -A; git commit -q -m "Add quarterly report"
export GIT_AUTHOR_DATE="2024-01-02T10:00:00+0000" GIT_COMMITTER_DATE="2024-01-02T10:00:00+0000"
echo "TODO: write summary" > summary.txt
git add -A; git commit -q -m "Add summary stub"
echo "oops, pasted the wrong thing" > report.txt
chmod -R a+rwX /home/labuser/work/notes
