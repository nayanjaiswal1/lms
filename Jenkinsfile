// Poll GitHub, build, and deploy MindForge to a k3s box.
// DEPLOY_TARGET=local deploys to the machine running this agent;
// user@host deploys to another k3s box over SSH (scripts/deploy-remote-k3s.sh).
// Setup: scripts/setup-jenkins.sh. Secrets file lives in the Jenkins credential
// "mindforge-secrets-env" (never in git).

// Runs cmd; when IMAGE_REGISTRY is ghcr.io/..., logged in first with a throwaway docker config
def registrySh(String cmd) {
  if (params.IMAGE_REGISTRY.startsWith('ghcr.io')) {
    withCredentials([usernamePassword(credentialsId: 'ghcr-token', usernameVariable: 'GHCR_USER', passwordVariable: 'GHCR_TOKEN')]) {
      withEnv(["CMD=${cmd}"]) {
        sh '''
          export DOCKER_CONFIG="$(mktemp -d)"
          trap 'rm -rf "$DOCKER_CONFIG"' EXIT
          echo "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin
          bash -c "$CMD"
        '''
      }
    }
  } else {
    sh cmd
  }
}

// Iterating change sets must not run as CPS code: a closure holding GitChangeSetList (not Serializable)
// breaks the pipeline's state save at the next step ("NotSerializableException: GitChangeSetList").
@NonCPS
def touchedPath(String prefix) {
  currentBuild.changeSets.any { cs -> cs.items.any { it.affectedPaths.any { p -> p.startsWith(prefix) } } }
}

// True when this build deploys to the machine running Jenkins (every stage that touches the local cluster).
def isLocal() { params.DEPLOY_TARGET == 'local' }

pipeline {
  agent { label 'built-in' } // must run on the k3s host (docker, kubectl, helm, rsync), not a container agent
  // 180 min: the first run after the lab-debug image changes verifies every platform recipe in 'Lab artifacts';
  // later runs only verify recipes whose hash changed (cache hits are free).
  options { disableConcurrentBuilds(); timeout(time: 180, unit: 'MINUTES'); timestamps(); buildDiscarder(logRotator(numToKeepStr: '20')) }
  triggers { pollSCM('H/2 * * * *') } // LAN-only host: no GitHub webhook can reach it
  environment {
    KUBECONFIG = "${JENKINS_HOME}/.kube/config"
    LAB_VERIFY_CACHE = "${JENKINS_HOME}/mindforge-lab-verify-cache" // the built-in agent's copy of the verified lab artifacts
  }
  parameters {
    string(name: 'DEPLOY_TARGET', defaultValue: 'local', description: 'local, or user@host of another k3s machine')
    string(name: 'BUILD_AGENT', defaultValue: 'laptop', description: 'Node label that runs Test + app image builds (e.g. laptop). set to built-in to build on the k3s host')
    string(name: 'IMAGE_REGISTRY', defaultValue: 'ghcr.io/nayanjaiswal1', description: 'registry prefix the k3s host can pull from (ghcr.io/<user> logs in with credential ghcr-token); blank = import images into local k3s (only when BUILD_AGENT is built-in)')
    string(name: 'DOMAIN', defaultValue: '', description: 'Hostname to serve on; blank = mindforge.<hostname>.local')
    // Defaults describe this box (polled builds run with them): the ideapad published on sadhaklab.in.
    string(name: 'DEPLOY_ENV', defaultValue: 'ideapad', description: 'Helm values/secrets set to deploy: dev, stage, prod or ideapad (k8s/chart/mindforge/values-<env>.yaml)')
    string(name: 'PUBLIC_HOST', defaultValue: 'sadhaklab.in', description: 'Internet hostname published through the Cloudflare Tunnel (chart value public.host); baked into the frontend image. Blank = LAN only. See docs/public-domain.md')
    string(name: 'TURNSTILE_SITE_KEY', defaultValue: '0x4AAAAAAFQ4eyVYHDUAahGd', description: 'Public Cloudflare Turnstile site key baked into the frontend image (the backend rejects forms without a token)')
    booleanParam(name: 'GOOGLE_OAUTH_ENABLED', defaultValue: true, description: 'Show Google sign-in (needs the host registered in the Google OAuth client)')
  }
  stages {
    stage('Prepare') {
      steps {
        withCredentials([file(credentialsId: 'mindforge-secrets-env', variable: 'SECRETS_FILE')]) {
          sh 'install -m 600 "$SECRETS_FILE" "k8s/secrets.${DEPLOY_ENV}.env"'
        }
        script {
          // The image bakes the hostname browsers use: the public host when published, else the LAN name.
          env.APP_DOMAIN = params.PUBLIC_HOST?.trim() ?: params.DOMAIN?.trim() ?: sh(script: 'echo "mindforge.$(hostname).local"', returnStdout: true).trim()
          env.DOMAIN = env.APP_DOMAIN
          env.GOOGLE_OAUTH_ENABLED = params.GOOGLE_OAUTH_ENABLED.toString()
          env.IMAGE_TAG = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim() // new tag per commit so k3s re-pulls
        }
      }
    }
    // One branch per component, all running at once. failFast: the first failure stops the rest, so a broken
    // frontend does not wait behind a long lab verification. Inside a branch the steps are ordered: an image
    // is only built once that component's checks have passed.
    stage('Build & Test') {
      failFast true
      parallel {
        stage('Backend') {
          stages {
            stage('Test') {
              steps { sh 'cd backend && go vet ./... && go test ./...' } // host go: internal/testdb needs the host Docker daemon
            }
            stage('Image') {
              when { expression { isLocal() } }
              agent { label params.BUILD_AGENT }
              steps { script { registrySh('bash scripts/build-k3s-local-images.sh backend') } }
            }
          }
        }
        stage('Frontend') {
          stages {
            stage('Check') {
              agent { label params.BUILD_AGENT }
              steps {
                // host dir (user-owned, unlike a named volume) keeps bun's package cache between runs (the container itself is throwaway)
                sh '''
                  mkdir -p "$HOME/.cache/mindforge-bun-cache"
                  docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/frontend:/app" -v "$HOME/.cache/mindforge-bun-cache:/bun-cache" -w /app -e HOME=/tmp -e BUN_INSTALL_CACHE_DIR=/bun-cache oven/bun:1.3.14 sh -c "bun install --frozen-lockfile && { bun run type-check & t=\\$!; bun run lint & l=\\$!; wait \\$t && wait \\$l; }"
                '''
              }
            }
            stage('Image') {
              when { expression { isLocal() } }
              agent { label params.BUILD_AGENT }
              steps { script { registrySh('bash scripts/build-k3s-local-images.sh frontend') } }
            }
          }
        }
        stage('Cluster setup') {
          when { expression { isLocal() } }
          steps {
            sh '''
              bash scripts/setup-k3s-local.sh
              if command -v sysbox-runc >/dev/null; then bash scripts/setup-sysbox-local.sh; fi
            '''
          }
        }
        // Platform labs are rendered + verified HERE, not in the app (docs/debug-labs.md B5).
        // Only recipes not already in the agent's verify cache (<recipe_hash>-<runtime_id>) run;
        // any failure fails the pipeline. The labset/cache hold graders and fix/cheat overlays:
        // only the new cache entries are stashed (Jenkins-internal) and only reports are archived.
        stage('Lab artifacts') {
          agent { label params.BUILD_AGENT } // needs docker (Go is fetched on demand); BUILD_AGENT=built-in verifies one sandbox at a time
          environment { LAB_VERIFY_PARALLEL = "${params.BUILD_AGENT == 'built-in' ? '1' : '2'}" }
          steps {
            sh '''
              set -eu
              command -v docker >/dev/null || { echo "Lab artifacts: 'docker' is not installed on agent $NODE_NAME (BUILD_AGENT=${BUILD_AGENT}); install it or set BUILD_AGENT=built-in" >&2; exit 1; }
              # the agent only needs Docker: Go is fetched (sha256-checked) into ~/.cache/mindforge-go when the one on PATH is older than backend/go.mod
              export PATH="$(bash scripts/ensure-go.sh):$PATH"
              docker info >/dev/null 2>&1 || { echo "Lab artifacts: the docker daemon is not reachable by the jenkins user on $NODE_NAME" >&2; exit 1; }
              docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
              docker build -t mindforge/lab-debug:1 -f lab-images/lab-debug/Dockerfile lab-images
              rid="$(docker run --rm --entrypoint cat mindforge/lab-debug:1 /opt/mindforge/RUNTIME_ID | tr -d '[:space:]')"
              cache="$HOME/.cache/mindforge-lab-verify"
              mkdir -p "$cache"
              rm -rf labset lab-cache-new lab-reports && mkdir -p lab-cache-new lab-reports
              (cd backend && go run ./cmd/coursegen blocks verify --parallel "$LAB_VERIFY_PARALLEL" --artifact ../labset \
                --cache "$cache" --prune --runtime-id "$rid" --report ../lab-reports/verify.json --git-sha "$GIT_COMMIT" --ci-build "$BUILD_NUMBER")
              # every live entry, not just new ones: --prune leaves only this runtime's recipes, and entries written by an earlier
              # (failed) build are cache hits now but never reached the built-in agent's cache that Check labs reads
              ls "$cache" | grep -v '[.]tmp-' | while read -r e; do cp -a "$cache/$e" lab-cache-new/; done
              echo "$rid" > lab-reports/runtime-id
              rm -rf labset
            '''
            stash name: 'lab-cache-new', includes: 'lab-cache-new/**', allowEmpty: true
            archiveArtifacts artifacts: 'lab-reports/**', allowEmptyArchive: true // reports only; NEVER labset/ or the cache
            sh 'rm -rf lab-cache-new'
          }
        }
        stage('Lab images') {
          when { expression { isLocal() } }
          steps {
            script {
              // images already in the registry are skipped; rebuild only when this build touched lab-images/
              def labChanged = touchedPath('lab-images/')
              withEnv(["FORCE_LAB_REBUILD=${labChanged ? 1 : 0}"]) { sh 'bash scripts/push-lab-images.sh' }
            }
          }
        }
      }
    }
    // Roll out: the gate proves every lab has a verified artifact BEFORE the backend is replaced, then deploy,
    // content seed and lab import in order.
    stage('Release') {
      stages {
        // Gate BEFORE Deploy (local target only): merge the new verify-cache entries into the built-in agent's cache and prove every
        // platform recipe has a verified artifact for this environment's lab runtime. A missing or stale artifact
        // fails here, so a backend is never rolled out while its labs cannot be published (no in-app fallback).
        stage('Check labs') {
          when { expression { isLocal() } }
          steps {
            unstash 'lab-cache-new'
            sh '''
              set -eu
              rm -rf labset
              trap 'rm -rf labset lab-cache-new' EXIT
              bash scripts/import-lab-artifacts.sh --target k8s --from-cache "$LAB_VERIFY_CACHE" --merge-cache lab-cache-new --assemble-only labset
            '''
          }
        }
        stage('Deploy') {
          steps {
            // restore point before migrations run; skipped for a remote target (its cluster is not reachable from here)
            sh 'if [ "$DEPLOY_TARGET" = "local" ]; then bash scripts/backup-db.sh; fi'
            sh '''
              if [ "$DEPLOY_TARGET" = "local" ]; then
                # a published host leaves `domain` (the LAN name) to the values file and sets public.host instead
                IMAGE_TAG="$IMAGE_TAG" IMAGE_REGISTRY="$IMAGE_REGISTRY" PUBLIC_HOST="$PUBLIC_HOST" \\
                  DOMAIN="$([ -n "$PUBLIC_HOST" ] || echo "$APP_DOMAIN")" bash scripts/deploy-k8s.sh "$DEPLOY_ENV"
              else
                bash scripts/deploy-remote-k3s.sh "$DEPLOY_TARGET" "$APP_DOMAIN"
              fi
            '''
          }
        }
        // Publish the CI-verified platform labs into the deployed backend, local or over SSH (DEPLOY_TARGET=user@host).
        // For a local target the cache was already proved complete by 'Check labs'; a remote target has no pre-deploy gate
        // (its lab image is only built inside deploy-remote-k3s.sh), so a missing artifact fails here, after the rollout.
        // The labset import only updates recipes that already exist as platform recipes, so a fresh or reset
        // database needs the generated course fixtures first. They are idempotent (ON CONFLICT upserts).
        stage('Seed content') {
          when { expression { isLocal() } }
          steps {
            // a broken course fixture marks the build unstable but must not block importing the other labs
            catchError(buildResult: 'UNSTABLE', stageResult: 'UNSTABLE') { sh 'SEED_TARGET=k8s bash scripts/db-seed-courses.sh' }
          }
        }
        stage('Import labs') {
          steps {
            unstash 'lab-cache-new'
            sh '''
              set -eu
              rm -rf labset
              trap 'rm -rf labset lab-cache-new' EXIT
              ssh_args=""; [ "$DEPLOY_TARGET" = "local" ] || ssh_args="--ssh $DEPLOY_TARGET"
              bash scripts/import-lab-artifacts.sh --target k8s $ssh_args --from-cache "$LAB_VERIFY_CACHE" --merge-cache lab-cache-new labset
            '''
          }
        }
      }
    }
    // Independent of each other (one hits the public host, one the cluster), so they run side by side.
    stage('Post-deploy checks') {
      parallel {
        // What a visitor and a student hit on the published host: pages, redirects, Google redirect_uri, content, labs.
        stage('Public smoke') {
          when { expression { isLocal() && params.PUBLIC_HOST?.trim() } }
          steps { sh 'bash scripts/verify-public.sh "$PUBLIC_HOST"' }
        }
        stage('Verify') {
          when { expression { isLocal() } }
          steps { sh 'bash scripts/verify-k3s-local.sh' }
        }
      }
    }
  }
  post {
    always { sh 'rm -f "k8s/secrets.${DEPLOY_ENV}.env"' }
    success { echo "Deployed: https://${env.APP_DOMAIN}" }
  }
}
