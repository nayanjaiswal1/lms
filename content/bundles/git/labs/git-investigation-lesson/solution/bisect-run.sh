cd ~/work/inventory
git bisect start HEAD v1.0 >/dev/null
git bisect run sh check.sh >/dev/null
git rev-parse refs/bisect/bad > ~/work/culprit.txt
git bisect reset
