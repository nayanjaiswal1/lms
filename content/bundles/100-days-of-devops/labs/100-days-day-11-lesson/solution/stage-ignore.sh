cd /home/labuser/work/day-11/shop
git reset -q --hard "$(git rev-list --max-parents=0 HEAD)"
cp ../starter/deploy.sh ../starter/debug.log ../starter/secrets.env .
printf '*.log\nsecrets.env\n' > .gitignore
git add .gitignore deploy.sh
git commit -q -m "Add deploy script"
