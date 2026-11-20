w=/home/labuser/work
rm -rf $w/moving $w/shop $w/answers
mkdir -p $w/moving/box/recipes $w/moving/box/old $w/moving/garage $w/answers
echo "Espresso 3.00 | Latte 4.50 | Mocha 5.00" > $w/moving/box/menu.txt
echo "18g in, 36g out, 28 seconds" > $w/moving/box/recipes/espresso.txt
echo "1 espresso + 200ml steamed milk" > $w/moving/box/recipes/latte.txt
echo "old menu" > $w/moving/box/old/menu-2019.bak
echo "old prices" > $w/moving/box/old/prices.bak
echo "draft" > $w/moving/box/recipes/mocha.bak
echo "tools list" > $w/moving/garage/tools.txt
echo "spare" > $w/moving/garage/spare.bak
head -c 2097152 /dev/urandom > $w/moving/garage/beans-inventory.csv
head -c 4096 /dev/urandom > $w/moving/box/old/receipts.csv
