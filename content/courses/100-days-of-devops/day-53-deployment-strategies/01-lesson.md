---
kind: lesson
id_key: 100-days/day-53/lesson
course: 100-days-of-devops
section: day-53-deployment-strategies
section_title: "Day 53: Deployment strategies"
section_position: 63
title: "Day 53: Rolling, blue-green and canary releases as scripts"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-ci:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-53
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo deploy-lab "$D/deploy-lab" >/dev/null
      cd "$D/deploy-lab"
      mkdir -p deploy
      cat > deploy/lib.sh <<'EOF'
    # Simulated servers for the lab. The caller sets ROOT to a directory that has servers/ and releases/.
    log() { echo "$*" >> "$ROOT/events.log"; }
    # deploy_to SERVER VERSION: put a release on a server (copies the release's health answer)
    deploy_to() {
      mkdir -p "$ROOT/servers/$1"
      cp "$ROOT/releases/$2/health" "$ROOT/servers/$1/health"
      echo "$2" > "$ROOT/servers/$1/version"
      log "deploy $1 $2"
    }
    # healthy SERVER: exit status 0 when the server answers ok
    healthy() {
      log "check $1"
      [ "$(cat "$ROOT/servers/$1/health" 2>/dev/null)" = ok ]
    }
    # current SERVER: print the version a server runs (empty when none)
    current() { cat "$ROOT/servers/$1/version" 2>/dev/null || true; }
    EOF
      cp deploy/lib.sh "$D/.orig/lib.sh"
      printf '# deploy-lab\n\nScripts in deploy/ source deploy/lib.sh and are called as ROOT=<dir> deploy/<script>.sh ...\n' > README.md
      git add -A && git commit -qm "initial: simulated servers library" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      cat > "$D/README.txt" <<'EOF'
    Repository: deploy-lab/. deploy/lib.sh simulates servers: deploy_to, healthy, current (read it). Write the three scripts in deploy/.
    A throw-away practice area: mkdir -p /tmp/play/releases/v1 /tmp/play/servers/s1 ... then run ROOT=/tmp/play deploy/rolling.sh v2 s1 s2 s3
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: rolling
    title: Roll a release out one server at a time
    points: 25
    is_stateful: true
    description: |
      Write `deploy/rolling.sh` (executable). Usage: `ROOT=<dir> deploy/rolling.sh VERSION SERVER...`. It sources `lib.sh` from its own directory and updates the servers **one at a time, in the order given**:

      - remember the server's current version (`current`), `deploy_to` the new version, then check `healthy`;
      - if the server is not healthy: put the old version back with `deploy_to`, print a message, **stop** (the remaining servers are never touched) and exit with status 1;
      - when every server is healthy, exit with 0.

      Do not check the server again after rolling it back. Commit and push the script.
    verification_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      [ -x deploy/rolling.sh ] || { echo "deploy/rolling.sh must exist and be executable"; exit 1; }
      [ -z "$(git status --porcelain deploy/rolling.sh)" ] || { echo "commit deploy/rolling.sh"; exit 1; }
      git fetch -q origin; git diff --quiet origin/main -- deploy/rolling.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf $T' EXIT
      mkdir -p $T/deploy; cp deploy/rolling.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
      mkfx() { rm -rf $1/servers $1/releases $1/events.log; mkdir -p $1/releases/v1 $1/releases/v2 $1/releases/v3; echo ok > $1/releases/v1/health; echo fail > $1/releases/v2/health; echo ok > $1/releases/v3/health
        for s in s1 s2 s3; do mkdir -p $1/servers/$s; echo ok > $1/servers/$s/health; echo v1 > $1/servers/$s/version; done; }
      mkfx $T
      ROOT=$T timeout 5 bash $T/deploy/rolling.sh v2 s1 s2 s3 >/dev/null 2>&1; rc=$?
      [ $rc = 1 ] || { echo "a failing release must end with exit status 1 (got $rc)"; exit 1; }
      for s in s1 s2 s3; do [ "$(cat $T/servers/$s/version)" = v1 ] || { echo "after a failed rollout server $s should run v1, it runs $(cat $T/servers/$s/version)"; exit 1; }; done
      [ "$(cat $T/events.log)" = "$(printf 'deploy s1 v2\ncheck s1\ndeploy s1 v1')" ] || { echo "unexpected sequence on failure: expected deploy s1 v2, check s1, deploy s1 v1 and nothing else. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
      mkfx $T
      ROOT=$T timeout 5 bash $T/deploy/rolling.sh v3 s1 s2 s3 >/dev/null 2>&1; rc=$?
      [ $rc = 0 ] || { echo "a healthy release must end with exit status 0 (got $rc)"; exit 1; }
      [ "$(cat $T/events.log)" = "$(printf 'deploy s1 v3\ncheck s1\ndeploy s2 v3\ncheck s2\ndeploy s3 v3\ncheck s3')" ] || { echo "a healthy rollout must update and check one server at a time. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
      mkfx $T; mkdir -p $T/releases/v0; echo ok > $T/releases/v0/health; echo v0 > $T/servers/s1/version; echo v0 > $T/servers/s2/version
      ROOT=$T timeout 5 bash $T/deploy/rolling.sh v2 s2 s1 >/dev/null 2>&1; rc=$?
      [ $rc = 1 ] && [ "$(cat $T/servers/s2/version)" = v0 ] && [ "$(cat $T/servers/s1/version)" = v0 ] && [ "$(cat $T/events.log)" = "$(printf 'deploy s2 v2\ncheck s2\ndeploy s2 v0')" ] || { echo "a rollback must put back the version the server ran before (v0 here) and keep the order given. Got: $(tr '\n' ';' < $T/events.log), exit $rc"; exit 1; }
    hint_context: |
      Hint 1: loop `for s in "$@"` after `v=$1; shift`, and `source "$(dirname "$0")/lib.sh"` at the top.
      Hint 2: `old=$(current "$s")`, `deploy_to "$s" "$v"`, then `if ! healthy "$s"; then ...; fi`.
      Hint 3: on failure: `deploy_to "$s" "$old"; echo "rolled back $s" >&2; exit 1`. Make it executable with `chmod +x` and commit with `git add deploy/rolling.sh`.
    explanation_context: |
      A rolling update replaces instances gradually, so capacity and availability stay high and a bad release is noticed on the first server instead of on all of them. Two rules make it safe: verify health before touching the next server, and stop on the first failure with the failed server restored. The cost is that old and new versions serve traffic at the same time, so releases must be compatible with their predecessor. The check runs your script against simulated servers with a bad and a good release and compares the exact sequence of actions, so ordering mistakes (all servers first, checks later) are visible.
    solution_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > deploy/rolling.sh <<'EOF'
      #!/bin/bash
      # Rolling update: one server at a time, health check each, roll back and stop on failure.
      source "$(dirname "$0")/lib.sh"
      v=$1; shift
      for s in "$@"; do
        old=$(current "$s")
        deploy_to "$s" "$v"
        if ! healthy "$s"; then
          deploy_to "$s" "$old"
          echo "rolled back $s to $old" >&2
          exit 1
        fi
      done
      EOF
      chmod +x deploy/rolling.sh
      git add -A; git commit -qm "deploy: rolling update"; git push -q origin main
  - id_key: bluegreen
    title: Switch traffic between two identical environments
    points: 25
    is_stateful: true
    description: |
      Write `deploy/bluegreen.sh` (executable). The two environments are the servers `blue` and `green`; the symlink `$ROOT/live` points at the one that serves traffic (`servers/blue` or `servers/green`).

      - `ROOT=<dir> deploy/bluegreen.sh VERSION`: deploy to the **idle** environment, check it is `healthy`; only then switch `live` to it **atomically** (create a temporary link and `mv -T` it over `live`). If it is not healthy, leave `live` untouched and exit 1. The old environment keeps its version.
      - `ROOT=<dir> deploy/bluegreen.sh rollback`: switch `live` back to the other environment (atomically); if that environment has no version, exit 1 and change nothing.

      Commit and push the script.
    verification_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      [ -x deploy/bluegreen.sh ] || { echo "deploy/bluegreen.sh must exist and be executable"; exit 1; }
      [ -z "$(git status --porcelain deploy/bluegreen.sh)" ] || { echo "commit deploy/bluegreen.sh"; exit 1; }
      git fetch -q origin; git diff --quiet origin/main -- deploy/bluegreen.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf $T' EXIT
      mkdir -p $T/deploy; cp deploy/bluegreen.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
      mkfx() { rm -rf $1/servers $1/releases $1/events.log $1/live $1/live.tmp; mkdir -p $1/releases/v1 $1/releases/v2 $1/releases/v3 $1/servers/blue; echo ok > $1/releases/v1/health; echo fail > $1/releases/v2/health; echo ok > $1/releases/v3/health
        echo ok > $1/servers/blue/health; echo v1 > $1/servers/blue/version; ln -s servers/blue $1/live; }
      run() { ROOT=$T timeout 5 bash $T/deploy/bluegreen.sh "$@" >/dev/null 2>&1; }
      mkfx $T
      run v2; rc=$?
      [ $rc = 1 ] || { echo "an unhealthy idle environment must give exit status 1 (got $rc)"; exit 1; }
      [ "$(readlink $T/live)" = servers/blue ] || { echo "live must stay on blue when green is unhealthy, it points at $(readlink $T/live)"; exit 1; }
      [ "$(cat $T/events.log)" = "$(printf 'deploy green v2\ncheck green')" ] || { echo "expected: deploy green v2, check green. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
      mkfx $T
      run v3; rc=$?
      [ $rc = 0 ] || { echo "a healthy deploy must exit 0 (got $rc)"; exit 1; }
      [ "$(readlink $T/live)" = servers/green ] || { echo "after a healthy deploy live must point at servers/green, it points at $(readlink $T/live)"; exit 1; }
      [ "$(cat $T/servers/blue/version)" = v1 ] && [ "$(cat $T/servers/green/version)" = v3 ] || { echo "blue must keep v1 and green must run v3"; exit 1; }
      [ "$(cat $T/events.log)" = "$(printf 'deploy green v3\ncheck green')" ] || { echo "expected: deploy green v3, check green. Got: $(tr '\n' ';' < $T/events.log)"; exit 1; }
      [ ! -e $T/live.tmp ] && [ -L $T/live ] || { echo "live must be a symlink and no temporary link may be left behind"; exit 1; }
      run rollback; rc=$?
      [ $rc = 0 ] && [ "$(readlink $T/live)" = servers/blue ] || { echo "rollback must point live back at servers/blue (exit $rc)"; exit 1; }
      [ "$(cat $T/events.log | wc -l)" = 2 ] || { echo "rollback must not deploy or check anything"; exit 1; }
      mkfx $T
      run rollback; rc=$?
      [ $rc = 1 ] && [ "$(readlink $T/live)" = servers/blue ] || { echo "rollback with no previous environment must exit 1 and leave live alone"; exit 1; }
      mkfx $T; run v3; run v1; rc=$?
      [ $rc = 0 ] && [ "$(readlink $T/live)" = servers/blue ] && [ "$(cat $T/servers/blue/version)" = v1 ] && [ "$(cat $T/servers/green/version)" = v3 ] || { echo "the idle environment alternates: after live moved to green, the next release goes to blue and live moves back (blue v1, green v3)"; exit 1; }
    hint_context: |
      Hint 1: find the idle side with `cur=$(basename "$(readlink "$ROOT/live")")`; the idle one is the other colour.
      Hint 2: atomic switch: `ln -s "servers/$idle" "$ROOT/live.tmp" && mv -T "$ROOT/live.tmp" "$ROOT/live"`. `ln -sfn` alone removes the old link first, which leaves a moment with no link.
      Hint 3: for `rollback` the target is the other colour; it must have a version (`[ -n "$(current "$other")" ]`), otherwise exit 1.
    explanation_context: |
      Blue-green keeps two complete environments. The new version is deployed and tested on the idle one while the live one serves users; switching is a single pointer change, so there is no half-updated state and the rollback is the same pointer change in the other direction, taking seconds. The costs are double capacity and the need to handle shared state (databases) compatibly. The switch must be atomic: replacing a symlink with `mv -T` is one rename, whereas removing and recreating it leaves a window with no link at all. The check follows the symlink after each scenario and also looks for leftovers.
    solution_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > deploy/bluegreen.sh <<'EOF'
      #!/bin/bash
      # Blue-green: deploy to the idle environment, check it, switch the live link atomically.
      source "$(dirname "$0")/lib.sh"
      cur=$(basename "$(readlink "$ROOT/live")")
      if [ "$cur" = blue ]; then idle=green; else idle=blue; fi
      switch() { ln -s "servers/$1" "$ROOT/live.tmp" && mv -T "$ROOT/live.tmp" "$ROOT/live"; }
      if [ "$1" = rollback ]; then
        [ -n "$(current "$idle")" ] || { echo "nothing to roll back to" >&2; exit 1; }
        switch "$idle"
        exit 0
      fi
      deploy_to "$idle" "$1"
      healthy "$idle" || { echo "$idle is unhealthy, live stays on $cur" >&2; exit 1; }
      switch "$idle"
      EOF
      chmod +x deploy/bluegreen.sh
      git add -A; git commit -qm "deploy: blue-green switch"; git push -q origin main
  - id_key: canary
    title: Shift traffic gradually and abort on errors
    points: 30
    is_stateful: true
    description: |
      Write `deploy/canary.sh` (executable). Usage: `ROOT=<dir> deploy/canary.sh VERSION`. The stable version runs on the server `stable`; the new one goes on the server `canary`.

      1. `deploy_to canary VERSION`.
      2. For each weight `10`, `50`, `100` in that order: write `$ROOT/weights` as the two lines `stable=<100-weight>` and `canary=<weight>`, append `canary=<weight>` to `$ROOT/weights.log`, then read the error rate (a percentage, one number) from `$ROOT/metrics/error_rate_<weight>`. If it is **above 2**, restore `weights` to `stable=100` / `canary=0`, append `canary=0` to `weights.log`, and exit 1.
      3. After all steps passed: `deploy_to stable VERSION`, restore `weights` to `stable=100` / `canary=0` and append `promote` to `weights.log`.

      Commit and push the script.
    verification_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      [ -x deploy/canary.sh ] || { echo "deploy/canary.sh must exist and be executable"; exit 1; }
      [ -z "$(git status --porcelain deploy/canary.sh)" ] || { echo "commit deploy/canary.sh"; exit 1; }
      git fetch -q origin; git diff --quiet origin/main -- deploy/canary.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf $T' EXIT
      mkdir -p $T/deploy; cp deploy/canary.sh $T/deploy/; cp $D/.orig/lib.sh $T/deploy/lib.sh
      mkfx() { rm -rf $1/servers $1/releases $1/events.log $1/weights $1/weights.log $1/metrics; mkdir -p $1/releases/v1 $1/releases/v3 $1/servers/stable $1/metrics; echo ok > $1/releases/v1/health; echo ok > $1/releases/v3/health
        echo ok > $1/servers/stable/health; echo v1 > $1/servers/stable/version; printf 'stable=100\ncanary=0\n' > $1/weights
        echo 0.4 > $1/metrics/error_rate_10; echo 0.9 > $1/metrics/error_rate_50; echo 1.2 > $1/metrics/error_rate_100; }
      mkfx $T
      ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
      [ $rc = 0 ] || { echo "a healthy canary must end with exit status 0 (got $rc)"; exit 1; }
      [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=100\npromote')" ] || { echo "weights.log for a good release should be canary=10, canary=50, canary=100, promote. Got: $(tr '\n' ';' < $T/weights.log)"; exit 1; }
      [ "$(cat $T/servers/stable/version)" = v3 ] || { echo "after promotion the stable server must run v3"; exit 1; }
      [ "$(cat $T/weights)" = "$(printf 'stable=100\ncanary=0')" ] || { echo "after promotion weights must be stable=100 and canary=0"; exit 1; }
      mkfx $T; echo 7.5 > $T/metrics/error_rate_50
      ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
      [ $rc = 1 ] || { echo "errors above 2 percent must end with exit status 1 (got $rc)"; exit 1; }
      [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=0')" ] || { echo "when the 50 percent step is bad, weights.log should be canary=10, canary=50, canary=0. Got: $(tr '\n' ';' < $T/weights.log)"; exit 1; }
      [ "$(cat $T/weights)" = "$(printf 'stable=100\ncanary=0')" ] && [ "$(cat $T/servers/stable/version)" = v1 ] || { echo "an aborted canary must leave stable=100, canary=0 and the stable server on v1"; exit 1; }
      mkfx $T; echo 2 > $T/metrics/error_rate_10; echo 2.01 > $T/metrics/error_rate_100
      ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
      [ $rc = 1 ] && [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=50\ncanary=100\ncanary=0')" ] || { echo "2 is acceptable, 2.01 is not (compare as numbers). Got: $(tr '\n' ';' < $T/weights.log), exit $rc"; exit 1; }
      mkfx $T; echo 5 > $T/metrics/error_rate_10
      ROOT=$T timeout 5 bash $T/deploy/canary.sh v3 >/dev/null 2>&1; rc=$?
      [ $rc = 1 ] && [ "$(cat $T/weights.log)" = "$(printf 'canary=10\ncanary=0')" ] && [ "$(cat $T/servers/stable/version)" = v1 ] || { echo "a bad first step (10 percent) must abort at once: weights.log canary=10, canary=0. Got: $(tr '\n' ';' < $T/weights.log), exit $rc"; exit 1; }
    hint_context: |
      Hint 1: `for w in 10 50 100; do ... done`; the stable share is `$((100 - w))`.
      Hint 2: shell arithmetic cannot compare decimals; use `awk -v r="$rate" 'BEGIN { exit !(r > 2) }'` which exits 0 when the rate is above 2.
      Hint 3: on abort, write `printf 'stable=100\ncanary=0\n' > "$ROOT/weights"`, append `canary=0` to `$ROOT/weights.log` and `exit 1` before the loop continues.
    explanation_context: |
      A canary exposes a new version to a small share of real traffic first and widens only while the numbers stay good. It catches problems that tests miss (load, real data) with a small blast radius, and the automatic abort turns "somebody must be watching a dashboard" into a rule. Details matter: decide the metric and the threshold in advance, compare numbers as numbers (strings and integer arithmetic misjudge 2.01 against 2), and make the abort path put the traffic back before it does anything else. The check feeds your script good, bad-in-the-middle and borderline measurements and compares the exact weight history.
    solution_script: |
      R=deploy-lab; D=/home/labuser/work/day-53
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      cat > deploy/canary.sh <<'EOF'
      #!/bin/bash
      # Canary release: 10, 50, 100 percent, abort when the error rate is above 2 percent.
      source "$(dirname "$0")/lib.sh"
      v=$1
      deploy_to canary "$v"
      for w in 10 50 100; do
        printf 'stable=%s\ncanary=%s\n' "$((100 - w))" "$w" > "$ROOT/weights"
        echo "canary=$w" >> "$ROOT/weights.log"
        rate=$(cat "$ROOT/metrics/error_rate_$w")
        if awk -v r="$rate" 'BEGIN { exit !(r > 2) }'; then
          printf 'stable=100\ncanary=0\n' > "$ROOT/weights"
          echo "canary=0" >> "$ROOT/weights.log"
          echo "error rate $rate at $w percent, aborted" >&2
          exit 1
        fi
      done
      deploy_to stable "$v"
      printf 'stable=100\ncanary=0\n' > "$ROOT/weights"
      echo promote >> "$ROOT/weights.log"
      EOF
      chmod +x deploy/canary.sh
      git add -A; git commit -qm "deploy: canary release"; git push -q origin main
---

A deployment is the riskiest moment of a release: the code is the same one you tested, but now real users, real data and real load meet it. **Deployment strategies** are ways to reduce the damage a bad release can do and to undo it fast. Today you write three of them as small scripts against simulated servers (`deploy/lib.sh`), the same logic a pipeline would call from a deploy job. The repository is `deploy-lab`; the deploy job itself is a thin wrapper:

```yaml
on:
  workflow_dispatch:
    inputs:
      strategy: { type: choice, options: [rolling, bluegreen, canary], default: rolling }
      version:  { type: string }
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ROOT=/srv/app deploy/${{ inputs.strategy }}.sh ${{ inputs.version }}
```

(Passing inputs into `run:` like that is shown for brevity; you learned on day 52 to hand them over through `env:`.) Keep the logic in tested scripts, not in YAML, so you can run it on a laptop and test it like any other code.

## Rolling update

Replace instances one at a time, or in small batches. After each one, check its health before moving on; if the check fails, restore that instance and stop. Users keep being served by the instances that were not touched. Requires that the old and new version can run side by side (same database schema, compatible API). Slow for large fleets but needs no extra capacity.

[[lab-task:1]]

## Blue-green

Run two identical environments. Blue serves traffic; deploy the new version to green, test it there, then flip the pointer (load balancer target, DNS record, or here a symlink). Rolling back is flipping back. The flip must be atomic, otherwise there is an instant with no environment; for a symlink the atomic form is "create `live.tmp`, then `mv -T live.tmp live`". It doubles capacity while both exist and does not remove the database compatibility question.

[[lab-task:2]]

## Canary

Send a small share of traffic (say 10 percent) to the new version, watch error rate and latency, then 50, then 100. A rule decides: a threshold on the error rate, evaluated at every step, with an automatic return to 0 percent. It limits the damage to the share of users in the canary and gives you real data before the full release. Choose the metric before the release, not during the incident, and compare it numerically.

```bash
if awk -v r="$rate" 'BEGIN { exit !(r > 2) }'; then   # exit 0 when r is above 2
  abort
fi
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d53-q1", "type": "mcq",
    "prompt": "Why is a rollback in a blue-green setup usually faster than in a rolling update?",
    "options": [
      {"id": "a", "text": "The old environment is still running intact, so rolling back is just pointing traffic at it again"},
      {"id": "b", "text": "Blue-green does not need any health checks"},
      {"id": "c", "text": "Rolling updates cannot be rolled back"},
      {"id": "d", "text": "The old version is rebuilt from source at rollback time"}
    ],
    "correct": "a",
    "explanation": "In a rolling update the old version was replaced instance by instance, so undoing means redeploying it. Blue-green keeps it untouched until you are sure." },
  { "id": "d53-q2", "type": "mcq",
    "prompt": "A canary release shows an error rate of 0.5 percent at 10 percent traffic and 9 percent at 50 percent traffic, and the rule is 'abort above 2 percent'. What should happen?",
    "options": [
      {"id": "a", "text": "Automatically return the traffic to the stable version and stop the rollout"},
      {"id": "b", "text": "Continue to 100 percent, since the first step was fine"},
      {"id": "c", "text": "Wait a day and look again"},
      {"id": "d", "text": "Deploy the canary to the stable servers to fix the errors"}
    ],
    "correct": "a",
    "explanation": "Each step is judged on its own numbers and the rule is automatic. Passing an earlier step does not excuse a bad one." }
] }
```
