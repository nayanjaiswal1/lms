umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/ledger
mkdir /home/labuser/work/ledger && cd /home/labuser/work/ledger
git init -q
A() { git add -A; GIT_AUTHOR_NAME="$3" GIT_AUTHOR_EMAIL="$4" GIT_COMMITTER_NAME="$3" GIT_COMMITTER_EMAIL="$4" GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
M() { A "$1" "$2" "Maya Lead" maya@example.com; }
echo "# Ledger" > ledger.txt;   M 2024-05-01 "Create ledger"
echo "Jan: 100" >> ledger.txt;  M 2024-05-02 "Add January entries"
echo "Feb: 120" >> ledger.txt;  M 2024-05-03 "Add February entries"
echo "Mar: 90" >> ledger.txt;   M 2024-05-04 "Add Marsh entries"
git switch -q -c feature/bonus
echo "bonus: 10" > bonus.txt;   M 2024-05-05 "Add bonus file"
git switch -q main
git switch -q -c feature/audit
echo "audit log" > auditlog.txt;  A 2024-05-06 "Add audit log" "Priya Auditor" priya@example.com
echo "audit summary" > summary.txt; A 2024-05-07 "Add audit summary" "Priya Auditor" priya@example.com
git switch -q main
echo "GARBAGE" >> ledger.txt
echo "api-key=abc" > secret.txt
git add secret.txt
chmod -R a+rwX /home/labuser/work/ledger
