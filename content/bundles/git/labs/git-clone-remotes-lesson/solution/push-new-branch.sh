cd ~/work/app
git switch -c feature/search
echo "search" > search.txt
git add search.txt
git commit -m "Add search stub"
git push -u origin feature/search