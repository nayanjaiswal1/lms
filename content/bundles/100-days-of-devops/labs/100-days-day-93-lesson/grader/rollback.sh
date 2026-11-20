cd /home/labuser/work/day-93/svc || exit 1
[ -z "$(git status --porcelain)" ] || { echo "the working tree has uncommitted changes: commit the rollback"; exit 1; }
for h in $(cat ../.orig/hashes.txt); do git merge-base --is-ancestor "$h" HEAD 2>/dev/null || { echo "history was rewritten: commit ${h:0:7} is no longer in the branch (roll back with a new commit, never with reset)"; exit 1; }; done
culprit=$(git log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)
git log --format=%B | grep -q "This reverts commit $culprit" || { echo "no commit reverts the culprit (git revert records 'This reverts commit <hash>')"; exit 1; }
grep -qx 'pool_size: 20' config.yaml || { echo "pool_size is not back to 20"; exit 1; }
grep -qx 'timeout_ms: 800' config.yaml || { echo "the later, unrelated change (timeout_ms: 800) was lost: undo only the culprit"; exit 1; }
grep -qx 'log_level: debug' config.yaml || { echo "the earlier change (log_level: debug) was lost: undo only the culprit"; exit 1; }
