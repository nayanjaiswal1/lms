D=/home/labuser/work/day-87
cd "$D/shop" || exit 1
git for-each-ref --format='%(refname)' | grep -q '^refs/original/' && { echo "refs/original still holds the old history (filter-branch backup): delete it"; exit 1; }
for b in $(cat "$D/.orig/blobs.txt"); do
  git cat-file -e "$b" 2>/dev/null && { echo "an old blob with a secret still exists in the repository (expire the reflog and prune)"; exit 1; }
done
gitleaks detect --source . --no-banner >/dev/null 2>&1 || { echo "gitleaks still finds a secret somewhere in the history:"; gitleaks detect --source . --no-banner --report-format json --report-path /dev/stdout 2>/dev/null | python3 -c "import sys,json;[print(' ',f['File'],f['RuleID'],f['Commit'][:7]) for f in json.load(sys.stdin)]"; exit 1; }
git log --reverse --format=%s | head -4 | tr '\n' '|' | grep -qx 'initial shop|add config|add deploy script|round totals|' || { echo "the original commits (messages and order) must be kept: rewrite them, do not recreate the repository"; exit 1; }
[ -s "$D/rotate.txt" ] || { echo "write rotate.txt: the credentials that must be rotated"; exit 1; }
r=$(tr 'A-Z' 'a-z' < "$D/rotate.txt")
echo "$r" | grep -q 'aws' || { echo "rotate.txt must name the AWS credentials"; exit 1; }
echo "$r" | grep -qE 'github|token' || { echo "rotate.txt must name the GitHub token"; exit 1; }
echo "$r" | grep -qE 'db|database|postgres' || { echo "rotate.txt is missing a leaked credential the scanner did not report"; exit 1; }
