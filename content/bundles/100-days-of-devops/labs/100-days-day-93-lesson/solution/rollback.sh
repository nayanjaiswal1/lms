cd /home/labuser/work/day-93/svc
git reset -q --hard "$(sed -n 4p ../.orig/hashes.txt)"
git revert --no-edit "$(git log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)" >/dev/null