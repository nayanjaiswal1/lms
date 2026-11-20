cd ~/work/shop
git switch -c feature/footer
echo "footer" > footer.txt
git add footer.txt
git commit -m "Add footer"
git switch main
git merge --no-ff --no-edit -m "Merge feature/footer" feature/footer
