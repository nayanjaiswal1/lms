cd /home/labuser/work/day-16/greeter
git switch -q main
if [ "$(git show HEAD:VERSION)" != 2.0.0 ]; then
  echo 2.0.0 > VERSION
  git commit -q -am "Release 2.0.0"
fi
git tag -f -a v2.0.0 -m "Release 2.0.0" HEAD