# shellcheck shell=bash
# scripts/kit-env.sh — source before anything that fetches the private shared kit
# (github.com/nayanjaiswal1/kit): go, bun, docker build. See docs/shared-kit.md.
#
# With the read-only deploy key (KIT_DEPLOY_KEY_FILE — Jenkins credential "kit-deploy-key" — or
# ~/.ssh/kit_deploy_key) git reaches kit over SSH. Without one, git uses your normal GitHub login.
# Docker builds get the key as the BuildKit secret kit_deploy_key: docker build "${KIT_DOCKER_SECRET[@]}" ...
export GOPRIVATE="github.com/nayanjaiswal1/*"
KIT_DOCKER_SECRET=()
KIT_KEY_FILE="${KIT_DEPLOY_KEY_FILE:-$HOME/.ssh/kit_deploy_key}"
if [[ -r "$KIT_KEY_FILE" ]]; then
  KIT_KNOWN_HOSTS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/github_known_hosts"
  export GIT_SSH_COMMAND="ssh -i $KIT_KEY_FILE -o IdentitiesOnly=yes -o UserKnownHostsFile=$KIT_KNOWN_HOSTS"
  export GIT_CONFIG_COUNT=1
  export GIT_CONFIG_KEY_0="url.ssh://git@github.com/nayanjaiswal1/kit.insteadOf"
  export GIT_CONFIG_VALUE_0="https://github.com/nayanjaiswal1/kit"
  KIT_DOCKER_SECRET=(--secret "id=kit_deploy_key,src=$KIT_KEY_FILE")
else
  KIT_KEY_FILE=""
fi
