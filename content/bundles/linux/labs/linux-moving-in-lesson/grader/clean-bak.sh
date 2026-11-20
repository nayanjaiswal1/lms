w=/home/labuser/work/moving
[ -z "$(find $w -name '*.bak')" ] &&
[ -f $w/garage/tools.txt ] && [ -f $w/box/old/receipts.csv ] && [ -f $w/garage/beans-inventory.csv ]
