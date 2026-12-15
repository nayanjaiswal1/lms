// Poll GitHub, build, and deploy MindForge to a k3s box.
// DEPLOY_TARGET=local deploys to the machine running this agent;
// user@host deploys to another k3s box over SSH (scripts/deploy-remote-k3s.sh).
// Setup: scripts/setup-jenkins.sh. Secrets file lives in the Jenkins credential
// "mindforge-secrets-env" (never in git).
//
// Notifications: failed / unstable / recovered builds are emailed to ALERT_EMAIL through the app's SMTP account and tracked as a "ci-failure" GitHub issue (scripts/ci-notify.sh, scripts/ci-github-issue.sh).
//
// Stages (shell lives in scripts/, this file only describes the flow):
//   Prepare            secrets file, image tag, public host, what changed since the last green build (scripts/ci-changed.sh:
//                      a polled docs/CI-only commit skips everything below; unchanged backend/frontend skip their tests and
//                      image build, unchanged content skips the lab/content stages, unchanged monitoring config skips Monitoring)
//   Lab runtime        resolve the lab-debug image recipes run in (and ship it to the 'Lab artifacts' agent)
//   Build & Test       parallel, failFast: Backend (Test > Image) | Frontend (Check > Image) | Cluster setup | Lab artifacts | Bundle verify
//   Resolve version    vX.Y.Z when this commit is a tagged release, else <last release>-dev.<build>+<sha>
//   Release            Tag images (releases only) > Check labs (gate) > Deploy (backup + migrate initContainer + helm) >
//                      Lab images (publish rehearsal, then push the verified ids) > Publish content > Import labs
//   Monitoring         Prometheus/Grafana + Loki/Alloy
//   Post-deploy checks parallel: Public smoke | Verify

// Runs cmd with IMAGE_REGISTRY = this build's PUSH_REGISTRY (blank = import into local k3s, nothing leaves the LAN);
// when that is ghcr.io/..., logged in first with a throwaway docker config
def registrySh(String cmd) {
  withKit { registryShInner(cmd) }
}

def registryShInner(String cmd) {
  withEnv(["IMAGE_REGISTRY=${env.PUSH_REGISTRY}"]) {
    if (env.PUSH_REGISTRY.startsWith('ghcr.io')) {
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
}

// The node that runs the Docker-based checks (Frontend Check, Lab artifacts) and, on a release, the image builds:
// BUILD_AGENT when it is online and its Docker daemon answers, else the k3s host. Every check still runs in full either
// way; only where it runs changes, so a laptop that is off or has Docker stopped can no longer fail the build.
def usableBuildAgent(String label) {
  if (label == 'built-in') { return label }
  try {
    def ok = false
    timeout(time: 1, unit: 'MINUTES') { // an offline agent never starts the block, so the timeout is what detects it
      node(label) { ok = sh(returnStatus: true, script: 'docker info >/dev/null 2>&1') == 0 }
    }
    if (ok) { return label }
    echo "BUILD_AGENT '${label}' has no working Docker: building on built-in"
  } catch (err) {
    echo "BUILD_AGENT '${label}' is unavailable (${err.message}): building on built-in"
  }
  return 'built-in'
}

// The pipeline-level KIT_DEPLOY_KEY_FILE is a file on the built-in node only; a stage on another agent (the laptop)
// must bind the key there itself, or kit-env.sh finds no key, falls back to HTTPS and the private kit fetch fails.
def withKit(Closure body) {
  withCredentials([sshUserPrivateKey(credentialsId: 'kit-deploy-key', keyFileVariable: 'KIT_DEPLOY_KEY_FILE')]) { body() }
}

// Restores a stash made by a stage that may have been skipped (RUN_LAB_VERIFY=false); a missing one is an empty dir,
// which downstream treats as "no new results": the lab cache assembles from its own entries, and mf publish accepts
// only bundles the database already serves.
def unstashIfPresent(String name) {
  try {
    unstash name
  } catch (err) {
    echo "No '${name}' stash (its stage was skipped): continuing with an empty ${name}/"
    sh "mkdir -p '${name}'"
  }
}

// Reports the build result two ways, each independent and best-effort (a missing config or a failing call is logged and
// never changes the build result): an email (scripts/ci-notify.sh) and a tracking GitHub issue (scripts/ci-github-issue.sh,
// token = the "github-repo" credential, which needs Issues read/write on the repo).
def notify(String status) {
  withEnv(["NOTIFY_STATUS=${status}", "NOTIFY_DURATION=${currentBuild.durationString.replace(' and counting', '')}"]) {
    try {
      sh 'bash scripts/ci-notify.sh'
    } catch (err) {
      echo "Email notification skipped: ${err.message}"
    }
    try {
      withCredentials([usernamePassword(credentialsId: 'github-repo', usernameVariable: 'GITHUB_USER', passwordVariable: 'GITHUB_TOKEN')]) {
        sh 'bash scripts/ci-github-issue.sh'
      }
    } catch (err) {
      echo "GitHub issue update skipped: ${err.message}"
    }
  }
}

// True when this build deploys to the machine running Jenkins (every stage that touches the local cluster).
def isLocal() { params.DEPLOY_TARGET == 'local' }


pipeline {
  agent { label 'built-in' } // must run on the k3s host (docker, kubectl, helm, rsync), not a container agent
  // 180 min: the first run after the lab-debug image changes verifies every platform recipe in 'Lab artifacts';
  // later runs only verify recipes whose hash changed (cache hits are free).
  // Builds queue, never abort: killing one mid `helm upgrade` leaves the release stuck in pending-upgrade.
  options { disableConcurrentBuilds(); timeout(time: 480, unit: 'MINUTES'); timestamps(); buildDiscarder(logRotator(numToKeepStr: '20')) }
  triggers { pollSCM('H/2 * * * *') } // LAN-only host: no GitHub webhook can reach it
  environment {
    // Read-only deploy key for the private shared kit (go, bun, docker builds); scripts/kit-env.sh picks it up.
    KIT_DEPLOY_KEY_FILE = credentials('kit-deploy-key')
    KUBECONFIG = "${JENKINS_HOME}/.kube/config"
    LAB_VERIFY_CACHE = "${JENKINS_HOME}/mindforge-lab-verify-cache" // the built-in agent's copy of the verified lab artifacts
    // The image ids the last fully passed 'Bundle verify' ran on (kept outside ~/.cache): the only lab images pushed and attested.
    VERIFIED_IMAGES_FILE = "${JENKINS_HOME}/mindforge-verified-lab-images"
    // What each lab image was built and served from (scripts/lib-lab-images.sh): images are rebuilt only for new inputs.
    LAB_IMAGE_STATE_DIR = "${JENKINS_HOME}/mindforge-lab-image-state"
  }
  parameters {
    string(name: 'DEPLOY_TARGET', defaultValue: 'local', description: 'local, or user@host of another k3s machine')
    string(name: 'BUILD_AGENT', defaultValue: 'laptop', description: 'Preferred node label for the Docker checks + release image builds (e.g. laptop). Falls back to built-in (the k3s host) when that node is offline or has no working Docker')
    string(name: 'IMAGE_REGISTRY', defaultValue: '', description: 'registry prefix for RELEASE builds only (ghcr.io/<user> logs in with credential ghcr-token). Every other build is built on the k3s host and imported into local k3s, so it uses no bandwidth. Blank = never push')
    string(name: 'DOMAIN', defaultValue: '', description: 'Hostname to serve on; blank = mindforge.<hostname>.local')
    // Defaults describe this box (polled builds run with them): the ideapad published on sadhaklab.in.
    string(name: 'DEPLOY_ENV', defaultValue: 'ideapad', description: 'Helm values/secrets set to deploy: dev, stage, prod or ideapad (k8s/chart/mindforge/values-<env>.yaml)')
    string(name: 'PUBLIC_HOST', defaultValue: 'sadhaklab.in', description: 'Internet hostname published through the Cloudflare Tunnel (chart value public.host); baked into the frontend image. Blank = LAN only. See docs/public-domain.md')
    string(name: 'ALERT_EMAIL', defaultValue: '', description: 'Recipient of failed / unstable / recovered build emails (sent with the app SMTP account); blank = ALERT_EMAIL from the secrets file, else no email')
    booleanParam(name: 'GOOGLE_OAUTH_ENABLED', defaultValue: true, description: 'Show Google sign-in (needs the host registered in the Google OAuth client)')
    // Skip switches for a manual "Build with Parameters". Polled builds keep the defaults (nothing skipped). Backup,
    // migrations and the deploy itself can never be skipped.
    booleanParam(name: 'SKIP_TESTS', defaultValue: false, description: 'Skip Backend test and Frontend check (use when GitHub Actions CI is already green for this commit)')
    booleanParam(name: 'SKIP_LABS', defaultValue: false, description: 'Skip every lab/content stage: Lab runtime, Lab artifacts, Bundle verify, Check labs, Lab images, Publish content, Import labs, Content drift. Deploys the app only; the served labs and courses stay as they are')
    booleanParam(name: 'SKIP_MONITORING', defaultValue: false, description: 'Skip the Monitoring stage (Prometheus/Grafana/Loki)')
    booleanParam(name: 'SKIP_POST_CHECKS', defaultValue: false, description: 'Skip Post-deploy checks (Public smoke, Verify, Content drift)')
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
          // What changed since the last green build. Only a poll-triggered build may skip anything: a manual build
          // (new parameters, a retry) always runs in full.
          def changed = sh(script: 'bash scripts/ci-changed.sh', returnStdout: true).trim()
          def polled = currentBuild.getBuildCauses('hudson.triggers.SCMTrigger$SCMTriggerCause').size() > 0
          env.RUN_BACKEND_TEST = (!polled || changed.contains('backend=true')).toString()
          env.RUN_LAB_VERIFY = (!polled || changed.contains('labs=true')).toString()
          env.RUN_BUNDLE_VERIFY = (!polled || changed.contains('bundles=true')).toString()
          env.RUN_FRONTEND_CHECK = (!polled || changed.contains('frontend=true')).toString()
          env.SKIP_BUILD = (polled && changed.contains('docs_only=true')).toString()
          // GitHub Actions' `ci` workflow already ran the same go test / type-check / lint on this commit: take its word for it
          // (scripts/ci-gh-handshake.sh; any doubt prints proven=false and the tests below run here as before).
          if (polled && env.SKIP_BUILD != 'true' && (env.RUN_BACKEND_TEST == 'true' || env.RUN_FRONTEND_CHECK == 'true')) {
            def proven = withCredentials([usernamePassword(credentialsId: 'github-repo', usernameVariable: 'GITHUB_USER', passwordVariable: 'GITHUB_TOKEN')]) {
              sh(script: 'bash scripts/ci-gh-handshake.sh', returnStdout: true).trim().contains('proven=true')
            }
            if (proven) { env.RUN_BACKEND_TEST = 'false'; env.RUN_FRONTEND_CHECK = 'false' }
          }
          if (params.SKIP_TESTS) { env.RUN_BACKEND_TEST = 'false'; env.RUN_FRONTEND_CHECK = 'false' }
          if (params.SKIP_LABS) { env.RUN_LAB_VERIFY = 'false'; env.RUN_BUNDLE_VERIFY = 'false' }
          env.RUN_LABS = (!params.SKIP_LABS && (!polled || changed.contains('content=true'))).toString()
          env.RUN_MONITORING = (!params.SKIP_MONITORING && (!polled || changed.contains('monitoring=true'))).toString()
          env.POLLED = polled.toString()
          def skipped = ['SKIP_TESTS', 'SKIP_LABS', 'SKIP_MONITORING', 'SKIP_POST_CHECKS'].findAll { params[it] }
          if (skipped) { currentBuild.description = "skipped: ${skipped.join(', ')}" }
          if (env.SKIP_BUILD == 'true') { currentBuild.description = 'docs/CI-only change: nothing built or deployed' }
        }
      }
    }
    // Names this build. A commit carrying a vX.Y.Z tag (made by release-please when its release PR is merged,
    // docs/release.md) is that release; any other commit is "<last release>-dev.<build>+<sha>". The tag appears
    // seconds after the merge, so a release commit waits for it; one that never gets a tag fails the build.
    stage('Resolve version') {
      when { expression { env.SKIP_BUILD != 'true' } }
      steps {
        script {
          def subject = sh(script: 'git log -1 --pretty=%s', returnStdout: true).trim()
          // The checkout already fetched every tag that existed then. Only a release commit can be ahead of its
          // tag, so only it re-fetches (with the checkout credential; the repo is private) until the tag shows up.
          withEnv(["WAIT_FOR_TAG=${subject ==~ /^chore(\(.*\))?: release .*/ ? 1 : 0}"]) {
            withCredentials([gitUsernamePassword(credentialsId: 'github-repo')]) {
              env.RELEASE_VERSION = sh(returnStdout: true, script: '''
                for i in 1 2 3 4 5 6 7 8; do
                  tag="$(git tag --points-at HEAD 'v*' | sort -V | tail -1)"
                  if [ -n "$tag" ] || [ "$WAIT_FOR_TAG" = 0 ]; then echo "$tag"; exit 0; fi
                  sleep 15
                  git fetch --tags --force origin >&2
                done
                echo "release commit has no v* tag" >&2; exit 1
              ''').trim()
            }
          }
          def sha = env.IMAGE_TAG
          def lastRelease = sh(script: "git describe --tags --abbrev=0 --match 'v*' || echo v0.0.0", returnStdout: true).trim()
          env.APP_VERSION = env.RELEASE_VERSION ?: "${lastRelease}-dev.${env.BUILD_NUMBER}+${sha}"
          // Only a release is pushed to the registry (internet upload). Any other build is built on the k3s host
          // (built-in) and imported into k3s under its sha tag: no upload, no pull.
          env.PUSH_REGISTRY = env.RELEASE_VERSION ? (params.IMAGE_REGISTRY ?: '').trim() : ''
          env.CHECK_NODE = usableBuildAgent(params.BUILD_AGENT)
          env.BUILD_NODE = env.PUSH_REGISTRY ? env.CHECK_NODE : 'built-in'
          env.LOCAL_IMAGES = env.PUSH_REGISTRY ? '' : '1'
          // A polled dev build reuses an image whose inputs are identical (scripts/build-k3s-local-images.sh).
          env.REUSE_IMAGES = (env.POLLED == 'true' && !env.RELEASE_VERSION) ? '1' : ''
          if (env.RELEASE_VERSION && env.PUSH_REGISTRY) {
            env.BUILT_TAG = sha // the commit sha the images are pushed under
            env.IMAGE_TAG = env.RELEASE_VERSION
          }
          currentBuild.displayName = "#${env.BUILD_NUMBER} ${env.APP_VERSION}"
          echo "Deploying ${env.APP_VERSION}"
        }
      }
    }
    // Above 85% disk the kubelet taints the node and the deploy's pods cannot schedule: free unused volumes and cache first.
    stage('Disk guard') {
      when { expression { env.SKIP_BUILD != 'true' } }
      steps { sh 'bash scripts/disk-guard.sh' }
    }
    // The lab-debug image is built in ONE place, here on the host that serves it, and only when its inputs changed. Recipes
    // are verified on exactly that image: an agent other than built-in gets it shipped (docker save | stash) unless it
    // already has the same layers. The stage also forces the verify stages when what they would vouch for is out of date.
    stage('Lab runtime') {
      when { expression { env.SKIP_BUILD != 'true' && env.RUN_LABS == 'true' } }
      steps {
        sh 'rm -rf lab-debug-image'
        script {
          def lines = sh(script: 'bash scripts/ci-lab-runtime.sh', returnStdout: true).trim().readLines()
          env.LAB_DEBUG_LAYERS = lines.find { it.startsWith('layers=') }.substring('layers='.length())
          if (lines.contains('bundles_stale=true')) { env.RUN_BUNDLE_VERIFY = 'true' }
          if (lines.contains('labs_missing=true')) { env.RUN_LAB_VERIFY = 'true' }
          if (env.RUN_LAB_VERIFY == 'true' && env.CHECK_NODE != 'built-in') {
            def agentLayers = ''
            node(env.CHECK_NODE) {
              agentLayers = sh(returnStdout: true, script: """
                docker image inspect -f '{{json .RootFS.Layers}}' mindforge/lab-debug:1 2>/dev/null | sha256sum | cut -c1-64
              """).trim()
            }
            if (agentLayers != env.LAB_DEBUG_LAYERS) {
              sh 'mkdir -p lab-debug-image && docker save mindforge/lab-debug:1 | gzip -1 > lab-debug-image/lab-debug.tar.gz'
              stash name: 'lab-debug-image', includes: 'lab-debug-image/**'
              sh 'rm -rf lab-debug-image'
            }
          }
        }
      }
    }
    // One branch per component, all running at once. failFast: the first failure stops the rest, so a broken
    // frontend does not wait behind a long lab verification. Inside a branch the steps are ordered: an image
    // is only built once that component's checks have passed.
    stage('Build & Test') {
      when { expression { env.SKIP_BUILD != 'true' } }
      failFast true
      parallel {
        stage('Backend') {
          stages {
            stage('Test') {
              when { expression { env.RUN_BACKEND_TEST == 'true' } } // unchanged since the last green build: already proven
              agent { label env.CHECK_NODE } // the 16-core laptop; internal/testdb needs that agent's Docker daemon
              steps { withKit { sh 'bash scripts/ci-backend-test.sh' } }
            }
            stage('Image') {
              when { expression { isLocal() } }
              agent { label env.BUILD_NODE }
              steps { script { registrySh('bash scripts/build-k3s-local-images.sh backend') } }
            }
          }
        }
        stage('Frontend') {
          stages {
            stage('Check') {
              when { expression { env.RUN_FRONTEND_CHECK == 'true' } }
              agent { label env.CHECK_NODE }
              steps { withKit { sh 'bash scripts/ci-frontend-check.sh' } } // type-check + lint in a throwaway bun container
            }
            stage('Image') {
              when { expression { isLocal() } }
              agent { label env.BUILD_NODE }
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
        // Only recipes not already in the agent's verify cache (<recipe_hash>-<runtime_id>-<checker_id>) run;
        // any failure fails the pipeline. The labset/cache hold graders and fix/cheat overlays:
        // only the new cache entries are stashed (Jenkins-internal) and only reports are archived.
        stage('Lab artifacts') {
          when { expression { env.RUN_LAB_VERIFY == 'true' } }
          // Runs on the build agent (the 16-core laptop; built-in when it is offline): the 4-core k3s host starved verify
          // under the parallel Backend/Frontend/Cluster work and failed healthy recipes on timing. Every live cache entry is
          // stashed below and merged into built-in's $LAB_VERIFY_CACHE by 'Check labs', so the agent's own cache
          // (default ~/.cache/mindforge-lab-verify, seeded from ghcr.io when empty) never has to match built-in's.
          agent { label env.CHECK_NODE }
          environment { LAB_VERIFY_PARALLEL = "${env.CHECK_NODE == 'built-in' ? '1' : '3'}" }
          steps {
            unstashIfPresent('lab-debug-image')
            script { withKit {
              def cacheEnv = env.CHECK_NODE == 'built-in' ? ["LAB_CACHE_DIR=${env.LAB_VERIFY_CACHE}"] : []
              withEnv(cacheEnv) {
                // a wiped host restores the lab image + verify cache from ghcr.io (this stage only); no credential = local state only
                try {
                  withCredentials([usernamePassword(credentialsId: 'ghcr-token', usernameVariable: 'GHCR_USER', passwordVariable: 'GHCR_TOKEN')]) {
                    withEnv(["LAB_STATE_REGISTRY=ghcr.io/${env.GHCR_USER.toLowerCase()}"]) {
                      sh '''
                        export DOCKER_CONFIG="$(mktemp -d)"
                        trap 'rm -rf "$DOCKER_CONFIG"' EXIT
                        # GHCR only restores/backs up lab state: an expired token must degrade to local state, never fail the build
                        echo "$GHCR_TOKEN" | docker login ghcr.io -u "$GHCR_USER" --password-stdin ||
                          { echo "WARNING: ghcr.io login failed (rotate the ghcr-token credential); Lab artifacts uses local state only"; unset LAB_STATE_REGISTRY; }
                        bash scripts/ci-lab-artifacts.sh
                      '''
                    }
                  }
                } catch (org.jenkinsci.plugins.credentialsbinding.impl.CredentialNotFoundException ignored) {
                  echo "ghcr-token credential missing: Lab artifacts uses local state only"
                  sh 'bash scripts/ci-lab-artifacts.sh'
                }
              }
            } }
            stash name: 'lab-cache-new', includes: 'lab-cache-new/**', allowEmpty: true
            archiveArtifacts artifacts: 'lab-reports/**', allowEmptyArchive: true // reports only; NEVER labset/ or the cache
            sh 'rm -rf lab-cache-new'
          }
        }
        // First-party course bundles verified the way tenants' are (mf verify: solution passes, untouched starter and empty
        // sandbox fail, three seeds, no network). Runs on built-in, the k3s host: the Docker and Kubernetes labs run a nested
        // daemon, which needs sysbox-runc, and the laptop agent (Docker Desktop) has none, so every one of those labs failed
        // there with "sandbox exited before becoming ready". Recipe/code labs are skipped by the verifier and covered by
        // 'Lab artifacts' + 'Check labs'. Results are stashed for 'Publish content' (no graders in them).
        stage('Bundle verify') {
          when { expression { isLocal() && env.RUN_BUNDLE_VERIFY == 'true' } }
          agent { label 'built-in' }
          steps {
            sh 'bash scripts/ci-bundle-verify.sh bundle-verify'
            stash name: 'bundle-verify', includes: 'bundle-verify/**'
            sh 'rm -rf bundle-verify'
          }
        }
      }
    }
    // Roll out: the gate proves every lab has a verified artifact BEFORE the backend is replaced, then deploy,
    // content publish and lab import in order.
    stage('Release') {
      when { expression { env.SKIP_BUILD != 'true' } }
      stages {
        // Release commits only: the image already built for this commit gets its vX.Y.Z tag, nothing is rebuilt.
        stage('Tag images') {
          when { expression { env.RELEASE_VERSION && isLocal() && env.PUSH_REGISTRY } }
          steps { script { registrySh('bash scripts/promote-release-images.sh "$BUILT_TAG" "$RELEASE_VERSION"') } }
        }
        // Gate BEFORE Deploy (local target only): merge the new verify-cache entries into the built-in agent's cache and prove every
        // platform recipe has a verified artifact for the lab-debug image 'Lab images' will push (the recorded local id, not
        // what the registry serves now), and that every recorded image can be pushed. A missing or stale artifact fails here,
        // so a backend is never rolled out while its labs cannot be published (no in-app fallback). Nothing is verified here.
        stage('Check labs') {
          when { expression { isLocal() && env.RUN_LABS == 'true' } }
          steps {
            unstashIfPresent('lab-cache-new')
            sh '''
              set -eu
              rm -rf labset
              trap 'rm -rf labset lab-cache-new' EXIT
              LAB_IMAGE="$(bash scripts/ci-lab-runtime.sh recorded)"
              export LAB_IMAGE
              bash scripts/import-lab-artifacts.sh --target k8s --from-cache "$LAB_VERIFY_CACHE" --merge-cache lab-cache-new --assemble-only labset
            '''
          }
        }
        // GitHub lints new migrations on PRs only; this also covers a direct push. Skipped with no recorded green build.
        stage('Migration lint') {
          steps {
            sh '''
              last="$(cat "$JENKINS_HOME/mindforge-last-green-sha" 2>/dev/null || true)"
              [ -z "$last" ] || bash scripts/lint-migrations.sh "$last"
            '''
          }
        }
        stage('Deploy') {
          steps {
            // restore point before migrations run; a remote target backs itself up inside deploy-remote-k3s.sh
            sh 'if [ "$DEPLOY_TARGET" = "local" ]; then bash scripts/backup-db.sh; fi'
            sh '''
              if [ "$DEPLOY_TARGET" = "local" ]; then
                # MinIO (built from source) and Piston come from the local registry: the deploy never needs a public pull for them
                bash scripts/ensure-infra-images.sh
                # a published host leaves `domain` (the LAN name) to the values file and sets public.host instead
                IMAGE_TAG="$IMAGE_TAG" IMAGE_REGISTRY="$PUSH_REGISTRY" LOCAL_IMAGES="$LOCAL_IMAGES" PUBLIC_HOST="$PUBLIC_HOST" \\
                  DOMAIN="$([ -n "$PUBLIC_HOST" ] || echo "$APP_DOMAIN")" bash scripts/deploy-k8s.sh "$DEPLOY_ENV"
              else
                bash scripts/deploy-remote-k3s.sh "$DEPLOY_TARGET" "$APP_DOMAIN"
              fi
            '''
          }
        }
        // As late as possible, because pods pull these tags: until 'Publish content' and 'Import labs' finish, the new images
        // serve the old content and labsets. A publish rehearsal (rolled back) runs first, so a refused attestation or a
        // content error stops the build before any tag moves. Pushes exactly the ids in VERIFIED_IMAGES_FILE (from this
        // build or the last one that verified these lab-images/ and content/bundles trees).
        stage('Lab images') {
          when { expression { isLocal() && env.RUN_LABS == 'true' } }
          steps {
            unstashIfPresent('bundle-verify')
            sh 'DRY_RUN=1 SEED_TARGET=k8s VERIFY_DIR=bundle-verify SERVED_IMAGES="$VERIFIED_IMAGES_FILE" MF_BLOCKS_VERIFIED=1 BACKFILL_LEGACY=1 bash scripts/db-seed-courses.sh'
            sh 'bash scripts/push-lab-images.sh'
          }
        }
        // First-party courses reach the database only as content bundles: `mf publish --all --bootstrap` inside the deployed
        // backend (scripts/content-publish.sh), with the 'Bundle verify' results and the blocks-verified attestation ('Check labs'
        // passed before Deploy). A fresh database gets release #1; a bundle already served is a no-op; a course whose digest
        // changed without a passing verify result fails the build here. The same script then loads the roadmap/plan/icon fixtures.
        // Platform lab recipes stay platform-owned: the labset import below only updates recipes that already exist as platform
        // recipes, which the published bundles create.
        stage('Publish content') {
          when { expression { isLocal() && env.RUN_LABS == 'true' } }
          steps {
            sh 'SEED_TARGET=k8s VERIFY_DIR=bundle-verify SERVED_IMAGES="$VERIFIED_IMAGES_FILE" MF_BLOCKS_VERIFIED=1 BACKFILL_LEGACY=1 bash scripts/db-seed-courses.sh'
            sh 'rm -rf bundle-verify'
          }
        }
        // Publish the CI-verified platform labs into the deployed backend, local or over SSH (DEPLOY_TARGET=user@host).
        // For a local target the cache was already proved complete by 'Check labs'; a remote target has no pre-deploy gate
        // (deploy-remote-k3s.sh ships the lab images from this host), so a missing artifact fails here, after the rollout.
        stage('Import labs') {
          when { expression { env.RUN_LABS == 'true' } }
          steps {
            unstashIfPresent('lab-cache-new')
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
    // Prometheus/Grafana + Loki/Alloy (logs outlive pods). Idempotent; a failure here marks the build unstable but never blocks a deploy.
    stage('Monitoring') {
      when { expression { env.SKIP_BUILD != 'true' && isLocal() && env.RUN_MONITORING == 'true' } }
      steps { catchError(buildResult: 'UNSTABLE', stageResult: 'FAILURE') { sh 'bash scripts/setup-monitoring.sh' } }
    }
    // Independent of each other (one hits the public host, one the cluster), so they run side by side.
    stage('Post-deploy checks') {
      when { expression { env.SKIP_BUILD != 'true' && !params.SKIP_POST_CHECKS } }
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
        // Read-only: every bundle course's live rows must equal its active release (a re-seed or hand edit shows here).
        // The offline bundle-vs-baseline drift check runs inside `go test ./...` (internal/contentpipeline/drift).
        stage('Content drift') {
          when { expression { isLocal() && env.RUN_LABS == 'true' } }
          steps { sh 'kubectl -n mindforge exec deploy/backend -- /app/mf drift --db' }
        }
      }
    }
  }
  post {
    success {
      script {
        // Record the green commit, the base of the next build's change detection (scripts/ci-changed.sh).
        // A build that skipped tests or labs proved nothing about them: keep the old base so the next build still runs them.
        if (!params.SKIP_TESTS && !params.SKIP_LABS) { sh 'git rev-parse HEAD > "$JENKINS_HOME/mindforge-last-green-sha"' }
        echo env.SKIP_BUILD == 'true' ? 'Nothing to deploy: docs/CI-only change' : "Deployed ${env.APP_VERSION}: https://${env.APP_DOMAIN}"
      }
    }
    failure { script { notify('FAILED') } }
    unstable { script { notify('UNSTABLE') } }
    fixed { script { notify('RECOVERED') } } // first green build after a failed/unstable one; routine successes stay quiet
    cleanup { sh 'rm -f "k8s/secrets.${DEPLOY_ENV}.env"' } // last: the notification above reads this file
  }
}
