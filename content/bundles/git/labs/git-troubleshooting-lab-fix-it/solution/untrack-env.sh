cd ~/work/fixit
git rm -q --cached .env
echo ".env" >> .gitignore
git add .gitignore
git commit -m "Stop tracking .env"
