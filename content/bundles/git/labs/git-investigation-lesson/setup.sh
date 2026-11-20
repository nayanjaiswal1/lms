umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/inventory /home/labuser/work/answers.txt /home/labuser/work/culprit.txt
mkdir /home/labuser/work/inventory && cd /home/labuser/work/inventory
git init -q
A() { git add -A; GIT_AUTHOR_NAME="$3" GIT_AUTHOR_EMAIL="$4" GIT_COMMITTER_NAME="$3" GIT_COMMITTER_EMAIL="$4" GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
printf 'rate=10\ntax() { echo $(( $1 * rate / 100 )); }\n' > tax.sh
A 2024-06-01 "Add tax calculator" "Alice Dev" alice@example.com
echo "# Inventory" > README.md
A 2024-06-02 "Add README" "Bob Docs" bob@example.com
printf '# shared helpers\nlog() { echo "$1"; }\n' > util.sh
A 2024-06-02 "Add util helpers" "Bob Docs" bob@example.com
printf 'price() { echo $(( $1 + $1 * 5 / 100 )); }\n' > price.sh
A 2024-06-03 "Add price helper" "Alice Dev" alice@example.com
printf 'discount() {\n  echo $(( $1 * 10 / 100 ))\n}\n' > discount.sh
A 2024-06-04 "Add discount helper" "Carol Pricing" carol@example.com
printf '. ./tax.sh\n[ "$(tax 200)" = 20 ] || { echo FAIL; exit 1; }\necho OK\n' > check.sh
A 2024-06-05 "Add check script" "Alice Dev" alice@example.com
git tag v1.0
printf 'shipping() {\n  if [ "$1" -gt 100 ]; then echo 0; else echo 7; fi\n  # free shipping above one hundred, flat rate seven otherwise\n  # the rate is charged per order and not per item in the cart\n  # international orders are handled by a separate carrier module\n  # remember to update the customer facing shipping policy page\n}\n' > shipping.sh
A 2024-06-06 "Add shipping helper" "Gina Shipping" gina@example.com
printf 'rate=15\ntax() { echo $(( $1 * rate / 100 )); }\n' > tax.sh
A 2024-06-07 "Speed up tax calc" "Dave Hotfix" dave@example.com
printf 'timeout=30\nLEGACY_FLAG=1\n' > config.sh
A 2024-06-08 "Misc changes" "Bob Docs" bob@example.com
printf 'discount() {\n\techo $(( $1 * 10 / 100 ))\n}\n' > discount.sh
A 2024-06-09 "Reindent scripts" "Eve Formatter" eve@example.com
printf '. ./util.sh\n' > shipping.sh
printf 'shipping() {\n  if [ "$1" -gt 100 ]; then echo 0; else echo 7; fi\n  # free shipping above one hundred, flat rate seven otherwise\n  # the rate is charged per order and not per item in the cart\n  # international orders are handled by a separate carrier module\n  # remember to update the customer facing shipping policy page\n}\n' >> util.sh
A 2024-06-10 "Move shipping helper to util.sh" "Frank Mover" frank@example.com
printf 'timeout=45\nLEGACY_FLAG=1\n' > config.sh
A 2024-06-11 "Bump timeout" "Alice Dev" alice@example.com
printf 'timeout=45\n' > config.sh
A 2024-06-12 "Tidy up" "Bob Docs" bob@example.com
git mv price.sh pricing.sh
A 2024-06-13 "Rename price helper" "Heidi Renamer" heidi@example.com
chmod -R a+rwX /home/labuser/work/inventory
