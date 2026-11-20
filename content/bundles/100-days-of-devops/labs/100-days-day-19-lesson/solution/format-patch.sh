cd /home/labuser/work/day-19/project
git fetch -q origin
git switch -q main
git switch -q -C topic/greeting-fix origin/main
sed -i 's/^Helo/Hello/' greeting.txt
git commit -q -am "Fix greeting typo"
echo "- Fixed greeting typo" > CHANGELOG.md
git add CHANGELOG.md
git commit -q -m "Add changelog"
rm -rf ../outgoing
git format-patch -q origin/main -o ../outgoing >/dev/null
git switch -q main
