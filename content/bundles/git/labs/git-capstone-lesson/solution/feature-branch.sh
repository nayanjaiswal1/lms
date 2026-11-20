cd ~/work && git clone /home/labuser/srv/git/storefront.git storefront && cd storefront
git switch -c feature/discount-banner
echo "SALE 10% off" > banner.txt && git add banner.txt && git commit -m "Add banner text"
echo "style: bold" >> banner.txt && git commit -am "WIP banner styling"
sed -i 's/^GREETING=.*/GREETING="Welcome to the store"/' app.sh && git commit -am "Update greeting"
