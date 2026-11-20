umask 000
git config --global init.defaultBranch main
git config --global safe.directory '*'
git config --global user.name "Lab Student"
git config --global user.email "student@lab.local"
rm -rf /home/labuser/work/vault /home/labuser/work/tree.txt /home/labuser/work/blob.txt
mkdir -p /home/labuser/work/vault && cd /home/labuser/work/vault
git init -q
M() { git add -A; GIT_AUTHOR_NAME="Maya Lead" GIT_AUTHOR_EMAIL=maya@example.com GIT_COMMITTER_NAME="Maya Lead" GIT_COMMITTER_EMAIL=maya@example.com GIT_AUTHOR_DATE="$1T10:00:00+0000" GIT_COMMITTER_DATE="$1T10:00:00+0000" git commit -q -m "$2"; }
echo "# Vault" > README.md; echo "mode=dev" > config.txt; M 2024-08-01 "Initial vault"
echo "mode=staging" > config.txt; M 2024-08-02 "Switch to staging"
GIT_COMMITTER_DATE="2024-08-02T12:00:00+0000" git tag -a v1 -m "Release 1"
echo "mode=prod" > config.txt; M 2024-08-03 "Go to production"
echo "keys" > keys.txt; M 2024-08-04 "Add key list"
git switch -q --detach HEAD~1
echo "experiment" > experiment.txt; M 2024-08-05 "Detached experiment"
git switch -q main 2>/dev/null
chmod -R a+rwX /home/labuser/work/vault
