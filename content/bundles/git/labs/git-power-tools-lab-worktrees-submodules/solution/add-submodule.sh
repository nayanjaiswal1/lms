cd ~/work/shop
git -c protocol.file.allow=always submodule add /home/labuser/srv/git/ui-lib.git vendor/ui-lib
git commit -m "Add ui-lib submodule"
