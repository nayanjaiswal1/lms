#!/bin/bash
# Build-time only: create the lab Gitea (admin "student", org "actions" with the
# stand-in actions, one registered host runner) and freeze it as ~/.ci-seed.
set -euo pipefail
CI=/home/labuser/.ci
U=http://127.0.0.1:3300; A="student:lab-student-pw"
export GITEA_WORK_DIR=$CI/gitea GITEA_CUSTOM=$CI/gitea/custom
mkdir -p $CI/gitea/{data,log,repos,custom/conf} $CI/runner
cat > $CI/gitea/custom/conf/app.ini <<INI
APP_NAME = lab-git
RUN_USER = labuser
RUN_MODE = prod
WORK_PATH = $CI/gitea
[server]
HTTP_ADDR = 127.0.0.1
HTTP_PORT = 3300
ROOT_URL = $U/
DISABLE_SSH = true
OFFLINE_MODE = true
LFS_START_SERVER = false
[database]
DB_TYPE = sqlite3
PATH = $CI/gitea/data/gitea.db
[repository]
ROOT = $CI/gitea/repos
[security]
INSTALL_LOCK = true
SECRET_KEY = lab-only-not-a-secret-key-lab-only
[service]
DISABLE_REGISTRATION = true
[log]
MODE = file
ROOT_PATH = $CI/gitea/log
LEVEL = warn
[actions]
ENABLED = true
DEFAULT_ACTIONS_URL = self
[indexer]
REPO_INDEXER_ENABLED = false
[webhook]
ALLOWED_HOST_LIST = *
[other]
SHOW_FOOTER_VERSION = false
INI
G="gitea -c $CI/gitea/custom/conf/app.ini"
$G web >$CI/gitea.out 2>&1 &
GP=$!
for _ in $(seq 1 120); do curl -sf -m 1 $U/api/healthz >/dev/null 2>&1 && break; sleep 0.5; done
$G admin user create --username student --password lab-student-pw --email student@lab.local --admin --must-change-password=false >/dev/null
J() { curl -sf -u $A -H 'Content-Type: application/json' "$@"; }
J -X POST $U/api/v1/orgs -d '{"username":"actions","visibility":"public"}' >/dev/null
git config --global user.name "Lab Seed"; git config --global user.email seed@lab.local; git config --global init.defaultBranch main
git config --global credential.helper store; printf "http://student:%s@127.0.0.1:3300\n" lab-student-pw > ~/.git-credentials
for spec in checkout:v4 upload-artifact:v4 download-artifact:v4 cache:v4; do
  n=${spec%%:*}; v=${spec##*:}
  J -X POST $U/api/v1/orgs/actions/repos -d "{\"name\":\"$n\",\"default_branch\":\"main\"}" >/dev/null
  rm -rf /tmp/a && mkdir /tmp/a && cp -a /opt/ci-actions/$n/. /tmp/a/ && cd /tmp/a && git init -q && git add -A && git commit -qm "$n $v (lab stand-in)"
  git tag "$v"; git tag "${v}.2.0"
  git push -q $U/actions/$n.git main "$v" "${v}.2.0"
done
cd /
T=$($G actions generate-runner-token)
cd $CI/runner
gitea-runner generate-config > config.yaml
sed -i -E 's/^(\s*capacity:).*/\1 3/; s/^(\s*fetch_interval:).*/\1 1s/' config.yaml
gitea-runner register -c config.yaml --no-interactive --instance $U --token "$T" --name lab-runner --labels ubuntu-latest:host >/dev/null 2>&1
kill $GP; wait $GP 2>/dev/null || true
rm -rf $CI/gitea/log/* $CI/gitea.out /tmp/a ~/.git-credentials ~/.gitconfig
mv $CI /home/labuser/.ci-seed
