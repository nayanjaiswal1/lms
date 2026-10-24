---
kind: lesson
id_key: 100-days/day-51/lesson
course: 100-days-of-devops
section: day-51-build-publish
section_title: "Day 51: Build and publish pipeline"
section_position: 61
title: "Day 51: Reproducible packages, checksums and an immutable release"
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
    D=/home/labuser/work/day-51
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo pkg-lab "$D/pkg-lab" >/dev/null
      cd "$D/pkg-lab"
      mkdir -p src scripts
      printf '#!/bin/bash\necho "pkg-lab 1.0"\n' > src/app.sh; chmod +x src/app.sh
      printf 'Small tool used to practise packaging.\n' > src/README.txt
      printf '1.0.0\n' > VERSION
      printf '# pkg-lab\n\nRelease artifacts are attached to the releases of this repository.\n' > README.md
      printf 'dist/\n' > .gitignore
      git add -A && git commit -qm "initial: tool and version file" && git push -q origin main
      git rev-parse HEAD > "$D/.orig/seed-sha"
      echo "Repository: pkg-lab/. Releases API: /api/v1/repos/student/pkg-lab/releases (assets are listed in each release). The job token comes from \${{ secrets.GITHUB_TOKEN }}; give the job permissions: contents: write." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: package
    title: Write a reproducible package script and build it in CI
    points: 30
    is_stateful: true
    description: |
      Write `scripts/package.sh` (executable, run from the repository root). It creates `dist/app-<VERSION>.tar.gz`, where `<VERSION>` is read from the file `VERSION`, containing the directory `src/` and the file `VERSION`, and `dist/SHA256SUMS` (made with `sha256sum`, run inside `dist/`).

      The package must be **reproducible**: building the same commit twice, even at different times and from different checkouts, must give a byte-identical archive (fix file order, owner, timestamps and the gzip header).

      Add `.gitea/workflows/pipeline.yml` (on pushes to `main`) with a job `build` that checks out, runs `scripts/package.sh` and uploads `dist/` as the artifact `dist`. Push and wait for it to finish.
    verification_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      [ -x scripts/package.sh ] || { echo "scripts/package.sh must exist and be executable"; exit 1; }
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      [ -z "$(git status --porcelain)" ] || { echo "commit all changes before the check"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf $T' EXIT
      V=$(cat VERSION)
      build() { rm -rf "$1" && git clone -q "$D/$R" "$1" && (cd "$1" && ./scripts/package.sh >/dev/null 2>&1); }
      build $T/a || { echo "scripts/package.sh failed in a fresh clone"; exit 1; }
      build $T/b || { echo "scripts/package.sh failed in a second fresh clone"; exit 1; }
      find $T/b -type f -not -path '*/.git/*' -exec touch -d '2031-05-05 05:05:05' {} +
      (cd $T/b && rm -rf dist && ./scripts/package.sh >/dev/null 2>&1)
      F=dist/app-$V.tar.gz
      [ -f $T/a/$F ] && [ -f $T/a/dist/SHA256SUMS ] || { echo "dist/app-$V.tar.gz and dist/SHA256SUMS must be created"; exit 1; }
      [ "$(sha256sum < $T/a/$F)" = "$(sha256sum < $T/b/$F)" ] || { echo "the package is not reproducible: two builds differ (sort the files, fix --mtime/--owner/--group, use gzip -n)"; exit 1; }
      (cd $T/a/dist && sha256sum -c SHA256SUMS >/dev/null 2>&1) || { echo "SHA256SUMS does not match the package"; exit 1; }
      tar tzf $T/a/$F | grep -q 'src/app.sh$' && tar tzf $T/a/$F | grep -q 'VERSION$' || { echo "the package must contain src/ and VERSION"; exit 1; }
      git clone -q "$D/$R" $T/c && (cd $T/c && echo 9.9.9 > VERSION && echo changed >> src/README.txt && ./scripts/package.sh >/dev/null 2>&1)
      [ -f $T/c/dist/app-9.9.9.tar.gz ] || { echo "package.sh must read the version from VERSION (a changed VERSION gave no dist/app-9.9.9.tar.gz) and build from the current files"; exit 1; }
      tar xzOf $T/c/dist/app-9.9.9.tar.gz src/README.txt | grep -q '^changed$' || { echo "the package must contain the current src/ files, not a stored copy"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: push and wait (ci-status pkg-lab)"; exit 1; }
      RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("pipeline.yml"))][-1].id')
      A=$HOME/.ci/artifacts/$RID/dist
      [ -f $A/app-$V.tar.gz ] || { echo "the run did not upload the artifact dist with app-$V.tar.gz"; exit 1; }
      [ "$(sha256sum < $A/app-$V.tar.gz)" = "$(sha256sum < $T/a/$F)" ] || { echo "the package built in CI differs from the one built locally for the same commit"; exit 1; }
    hint_context: |
      Hint 1: `tar --sort=name --mtime='UTC 2020-01-01' --owner=0 --group=0 --numeric-owner -cf - src VERSION | gzip -n > dist/app-$V.tar.gz`. `gzip -n` leaves out the file name and the time in the gzip header.
      Hint 2: `V=$(cat VERSION)`, `mkdir -p dist`, and write the checksum from inside `dist/` so the file has no directory in it: `(cd dist && sha256sum app-$V.tar.gz > SHA256SUMS)`.
      Hint 3: the workflow: trigger `on: push: branches: [main]`, job `build`, steps checkout, `run: ./scripts/package.sh`, then `uses: actions/upload-artifact@v4` with `name: dist` and `path: dist/`. Remember `chmod +x scripts/package.sh` before committing.
    explanation_context: |
      A **reproducible build** gives the same bytes for the same inputs. Without that you cannot tell whether two packages are the same thing, a checksum is meaningless, and a rebuilt package may differ from the one you tested. The usual sources of difference are file order, owner ids, modification times and metadata inside the compression format; each has a flag. The check builds the commit twice in fresh clones, touches every file in the second one to a different time, and also compares the result with the artifact your CI run produced.
    solution_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
      mkdir -p scripts
      cat > scripts/package.sh <<'EOF'
      #!/bin/bash
      # Reproducible package: same input, same bytes.
      set -euo pipefail
      cd "$(dirname "$0")/.."
      V=$(cat VERSION)
      mkdir -p dist
      tar --sort=name --mtime='UTC 2020-01-01' --owner=0 --group=0 --numeric-owner -cf - src VERSION | gzip -n > "dist/app-$V.tar.gz"
      (cd dist && sha256sum "app-$V.tar.gz" > SHA256SUMS)
      echo "built dist/app-$V.tar.gz"
      EOF
      chmod +x scripts/package.sh
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/pipeline.yml <<'EOF'
      name: pipeline
      on:
        push:
          branches: [main]
      jobs:
        build:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: ./scripts/package.sh
            - uses: actions/upload-artifact@v4
              with:
                name: dist
                path: dist/
      EOF
      git add -A; git commit -qm "build: reproducible package and CI build"; git push -q -f origin main
      ci-wait $R 60
  - id_key: publish
    title: Publish the package as a release, only from main
    points: 30
    is_stateful: true
    verify_timeout_seconds: 110
    description: |
      Extend `pipeline.yml` with a job `publish` that runs after `build` and publishes the package.

      - It runs **only** for a push to `main` (a condition on `github.ref` and `github.event_name`) and has `permissions: contents: write`.
      - It downloads the artifact `dist` into `got/` and creates the release `v<VERSION>` through the Gitea API (`${{ secrets.GITHUB_TOKEN }}` as `Authorization: token ...`, `${{ github.server_url }}` and `${{ github.repository }}` for the address), then attaches `app-<VERSION>.tar.gz` and `SHA256SUMS` as release assets.

      Push and wait. The release assets must be byte-identical to the artifact that `build` produced.
    verification_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/pipeline.yml"))
      except Exception: print("cannot read .gitea/workflows/pipeline.yml"); sys.exit(1)
      p = (d.get("jobs") or {}).get("publish")
      if not p: print("job publish is required"); sys.exit(1)
      n = p.get("needs", []); n = [n] if isinstance(n, str) else n
      if "build" not in n: print("publish must declare needs: build"); sys.exit(1)
      c = str(p.get("if", ""))
      if "github.ref" not in c or "github.event_name" not in c: print("publish must run only for a push to main: if: github.ref == 'refs/heads/main' && github.event_name == 'push'"); sys.exit(1)
      perm = p.get("permissions") or d.get("permissions") or {}
      if perm.get("contents") != "write": print("publish needs permissions: contents: write"); sys.exit(1)
      steps = p.get("steps") or []
      if not any(str(s.get("uses", "")).startswith("actions/download-artifact") for s in steps): print("publish must download the artifact dist with actions/download-artifact"); sys.exit(1)
      import re
      run = re.sub(r"(^|\s)#.*", "", " ".join(str(x.get("run", "")) for x in steps))
      if "secrets.GITHUB_TOKEN" not in str(steps) or "/releases" not in run or "curl" not in run: print("publish must create the release with curl through the API (/releases) using ${{ secrets.GITHUB_TOKEN }}"); sys.exit(1)
      PY
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commit to origin main"; exit 1; }
      V=$(cat VERSION)
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: push and wait"; exit 1; }
      # Proof the JOB makes the release: push a fresh, unseen version of a copy of your repo to a throwaway repo
      # and wait for ITS run. A release you made by hand in pkg-lab cannot appear there.
      U=http://127.0.0.1:3300; X=probe-$(date +%s)-$RANDOM; T=$(mktemp -d)
      trap 'ci-curl -s -X DELETE $U/api/v1/repos/student/$X >/dev/null 2>&1; rm -rf $T' EXIT
      ci-curl -sf -H 'Content-Type: application/json' -X POST $U/api/v1/user/repos -d "{\"name\":\"$X\",\"default_branch\":\"main\"}" >/dev/null || { echo "verifier: cannot create the throwaway repo"; exit 1; }
      git clone -q "$D/$R" $T/w && cd $T/w || exit 1
      PV=8.$RANDOM.$((RANDOM+1)); echo $PV > VERSION; git commit -qam "probe: version $PV"
      git remote set-url origin $U/student/$X.git; git push -q origin HEAD:main || { echo "verifier: cannot push the throwaway repo"; exit 1; }
      ci-wait $X 90 || { echo "the pipeline did not finish for a fresh push (a copy of your repo)"; exit 1; }
      J=$(ci-latest $X)
      echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "the pipeline failed on a fresh version $PV: it must work for any VERSION, not just yours"; exit 1; }
      echo "$J" | jq -e '[.runs[].jobs[]|select(.name=="publish")]|length>=1 and any(.[]; .conclusion=="success")' >/dev/null || { echo "the publish job did not run on a push to main"; exit 1; }
      REL=$(ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/v$PV) || { echo "a fresh push of version $PV created no release v$PV: the publish job must create it from VERSION"; exit 1; }
      echo "$REL" | jq -e --arg a "app-$PV.tar.gz" '[.assets[].name]|(index($a)!=null) and (index("SHA256SUMS")!=null)' >/dev/null || { echo "release v$PV needs the assets app-$PV.tar.gz and SHA256SUMS"; exit 1; }
      RID=$(echo "$J" | jq -r '[.runs[]|select(.path|test("pipeline.yml"))][-1].id')
      A=$HOME/.ci/artifacts/$RID/dist
      for f in app-$PV.tar.gz SHA256SUMS; do
        url=$(echo "$REL" | jq -r --arg n $f '.assets[]|select(.name==$n)|.browser_download_url')
        [ "$(ci-curl -sf "$url" | sha256sum)" = "$(sha256sum < $A/$f)" ] || { echo "release asset $f differs from the artifact built by that run"; exit 1; }
      done
      # only main publishes: a push of another branch with a new version must not create a release
      SV=8.$RANDOM.$((RANDOM+1)); echo $SV > VERSION; git commit -qam "probe: side $SV"; git push -q origin HEAD:refs/heads/side
      sleep 4
      for _ in $(seq 1 60); do ci-latest $X side | jq -e 'all(.runs[]; .status=="completed")' >/dev/null && break; sleep 1; done
      ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/v$SV >/dev/null && { echo "a push to a branch other than main created release v$SV: publish must run only for main"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: `publish:` with `needs: build`, `if: github.ref == 'refs/heads/main' && github.event_name == 'push'` and `permissions:` then `contents: write`.
      Hint 2: create the release with `curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" -d '{"tag_name":"v1.0.0","name":"v1.0.0"}'` where `API=${{ github.server_url }}/api/v1/repos/${{ github.repository }}` and `T` comes from `env: T: ${{ secrets.GITHUB_TOKEN }}`; the JSON answer contains the release `id`.
      Hint 3: attach each file with `curl -sf -H "Authorization: token $T" -F attachment=@got/app-$V.tar.gz "$API/releases/$ID/assets?name=app-$V.tar.gz"` (`jq -r .id` extracts the id). Use the downloaded files in `got/`, never rebuild.
    explanation_context: |
      Publishing is the one step with side effects outside the pipeline, so it is gated: only a push to the protected branch, only after the build, and with the narrowest permissions that work (`contents: write`; everything else stays read-only). The token is created for the run and expires with it. Publish the **same artifact** the build job made: the check compares the bytes of the release assets with the stored artifact, which also shows the chain from source to package to release. The step uses the forge's own API; for a package registry or a container registry the shape is the same (authenticate with the job token, upload, verify).
    solution_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      ci-curl -s -X DELETE http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v$(cat VERSION) >/dev/null
      cat > .gitea/workflows/pipeline.yml <<'EOF'
      name: pipeline
      on:
        push:
          branches: [main]
      jobs:
        build:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
            - run: ./scripts/package.sh
            - uses: actions/upload-artifact@v4
              with:
                name: dist
                path: dist/
        publish:
          needs: build
          if: github.ref == 'refs/heads/main' && github.event_name == 'push'
          runs-on: ubuntu-latest
          permissions:
            contents: write
          steps:
            - uses: actions/checkout@v4
            - uses: actions/download-artifact@v4
              with:
                name: dist
                path: got
            - name: publish release
              env:
                T: ${{ secrets.GITHUB_TOKEN }}
                API: ${{ github.server_url }}/api/v1/repos/${{ github.repository }}
              run: |
                V=$(cat VERSION)
                if curl -sf -H "Authorization: token $T" "$API/releases/tags/v$V" >/dev/null; then
                  echo "version $V already published"
                  exit 0
                fi
                ID=$(curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" \
                  -d "{\"tag_name\":\"v$V\",\"target_commitish\":\"${{ github.sha }}\",\"name\":\"v$V\"}" | jq -r .id)
                for f in "app-$V.tar.gz" SHA256SUMS; do
                  curl -sf -H "Authorization: token $T" -F "attachment=@got/$f" "$API/releases/$ID/assets?name=$f" >/dev/null
                done
                echo "published $V"
      EOF
      git add -A; git commit -qm "ci: publish the package as a release"; git push -q -f origin main
      ci-wait $R 80
  - id_key: immutable
    title: Keep published versions immutable
    points: 25
    is_stateful: true
    description: |
      A published version must never change. Make the pipeline respect that:

      1. Bump the version: write `1.0.1` into `VERSION`, commit and push. The pipeline publishes the release `v1.0.1` as well.
      2. Then push another commit that changes only `src/README.txt` and **not** the version. The publish job must not touch the existing release: it succeeds, prints `version 1.0.1 already published` and leaves the assets of `v1.0.1` unchanged.

      Both releases `v1.0.0` and `v1.0.1` must end up with their own tarball.
    verification_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      git fetch -q origin; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
      [ "$(cat VERSION)" = 1.0.1 ] || { echo "VERSION should be 1.0.1"; exit 1; }
      git log --format=%H -n 1 -- VERSION >/dev/null
      [ "$(git diff --name-only HEAD~1 HEAD)" = "src/README.txt" ] || { echo "the last commit should change only src/README.txt"; exit 1; }
      J=$(ci-latest $R)
      echo "$J" | jq -e '[.runs[]|select(.path|test("pipeline.yml"))]|length>=1 and all(.[]; .status=="completed" and .conclusion=="success")' >/dev/null || { echo "no green pipeline.yml run for the latest commit: wait and check ci-status pkg-lab"; exit 1; }
      ci-logs $R publish | grep -q "^version 1.0.1 already published$" || { echo "the publish job of the last run must print: version 1.0.1 already published"; exit 1; }
      for v in 1.0.0 1.0.1; do
        REL=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v$v) || { echo "release v$v is missing"; exit 1; }
        echo "$REL" | jq -e --arg a "app-$v.tar.gz" '[.assets[].name]|index($a)!=null' >/dev/null || { echo "release v$v has no app-$v.tar.gz"; exit 1; }
        n=$(echo "$REL" | jq '.assets|length'); [ "$n" = 2 ] || { echo "release v$v should have exactly 2 assets, it has $n (assets must not be uploaded twice)"; exit 1; }
      done
      # the v1.0.1 tarball is the one built from the commit the release tag points at, not from the later README change
      git fetch -q --tags --force origin; C=$(git rev-parse "v1.0.1^{commit}") || { echo "tag v1.0.1 is missing"; exit 1; }
      [ "$C" != "$(git rev-parse HEAD)" ] || { echo "the README commit must come after the release commit"; exit 1; }
      U=http://127.0.0.1:3300/api/v1/repos/student/$R; pub=0
      for id in $(ci-curl -sf $U/actions/runs | jq -r --arg s "$C" '.workflow_runs[]|select(.head_sha==$s and (.path|test("pipeline.yml")))|.id'); do
        jid=$(ci-curl -sf $U/actions/runs/$id/jobs | jq -r '[.jobs[]|select(.name=="publish")][0].id // empty'); [ -n "$jid" ] || continue
        ci-curl -sf $U/actions/jobs/$jid/logs | grep -q 'version 1\.0\.1 already published$' || pub=1
      done
      [ $pub = 1 ] || { echo "the pipeline run of the v1.0.1 commit did not publish the release itself: only the later README run may say 'already published'"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf $T' EXIT
      git clone -q "$D/$R" $T/r && (cd $T/r && git checkout -q $C && ./scripts/package.sh >/dev/null 2>&1)
      url=$(ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v1.0.1 | jq -r '.assets[]|select(.name=="app-1.0.1.tar.gz")|.browser_download_url')
      [ "$(ci-curl -sf "$url" | sha256sum)" = "$(sha256sum < $T/r/dist/app-1.0.1.tar.gz)" ] || { echo "the v1.0.1 asset was replaced: published versions must stay immutable"; exit 1; }
    hint_context: |
      Hint 1: change the version with `echo 1.0.1 > VERSION`, commit with a message such as `release: 1.0.1` and push.
      Hint 2: the check that makes publishing safe is the `if curl -sf ... "$API/releases/tags/v$V"` test at the start of the publish step: when the release exists, print `version $V already published` and `exit 0`. If you built the previous task that way, this task needs no workflow change.
      Hint 3: after the version bump wait for the run, then `echo "more notes" >> src/README.txt`, commit and push; the next run must print the message.
    explanation_context: |
      A published version is a promise: anyone who downloaded `1.0.1` last week must get exactly the same bytes today, and a checksum recorded in a deployment file must keep matching. So publishing is **create-only**: the pipeline skips (successfully) when the version exists, and a changed package needs a new version number. Overwriting a released file is how supply-chain incidents and "works on my machine" mysteries begin. The check recomputes the 1.0.1 package from the version-bump commit and requires the release asset to be exactly that, not the later rebuild.
    solution_script: |
      R=pkg-lab; D=/home/labuser/work/day-51
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      API=http://127.0.0.1:3300/api/v1/repos/student/$R
      ci-curl -s -X DELETE $API/releases/tags/v1.0.1 >/dev/null; ci-curl -s -X DELETE $API/tags/v1.0.1 >/dev/null
      echo 1.0.1 > VERSION
      git add -A; git commit -q --allow-empty -m "release: 1.0.1"; git push -q origin main
      ci-wait $R 80
      echo "Notes added after the release." >> src/README.txt
      git add -A; git commit -qm "docs: notes"; git push -q origin main
      ci-wait $R 80
---

CI becomes CD when the pipeline produces something others can install. This lesson builds the typical chain: build a package, prove it is reproducible, publish it from the main branch only, and never change a published version. The repository is `pkg-lab`. The lab has no container daemon, so the package is a tarball and the registry is the repository's release page; the structure is the same as for a container image pushed to a registry (build once, tag with a version, push, never overwrite).

## Build once, reproducibly

```bash
V=$(cat VERSION)
tar --sort=name --mtime='UTC 2020-01-01' --owner=0 --group=0 --numeric-owner \
    -cf - src VERSION | gzip -n > "dist/app-$V.tar.gz"
(cd dist && sha256sum "app-$V.tar.gz" > SHA256SUMS)
```

Normal `tar | gzip` embeds the current time, the user id and the file order of the filesystem, so two builds of the same source differ. The flags above remove each source of noise. Reproducible builds let anyone rebuild a release and compare it with what you published, and make a checksum mean something. Keep the build in a script in the repository (`scripts/package.sh`) so the pipeline and a developer run the same thing.

[[lab-task:1]]

## Publish from main only, with minimal permissions

The publish job is the dangerous one, so it is guarded three ways: it `needs` the build, it only runs for a push to the protected branch, and it gets only the permission it needs.

```yaml
  publish:
    needs: build
    if: github.ref == 'refs/heads/main' && github.event_name == 'push'
    permissions:
      contents: write
```

Runs triggered by pull requests must not publish and should not see write tokens. The job downloads the artifact made by `build` (do not rebuild!) and talks to the API with the short-lived `${{ secrets.GITHUB_TOKEN }}`. With a real registry you would use its login and push commands in the same place.

[[lab-task:2]]

## Versions are immutable

Make the publish step **idempotent and create-only**: look up the version first; if it exists print a clear message and finish successfully, otherwise create it. Then re-running a pipeline, a docs-only commit or a retry cannot corrupt a release. Changing a published package requires a new version number. Related habits: tag the release with the version (`v1.0.1`), keep a `latest` pointer separate from the immutable versions if you need one, and record the checksum next to the file.

```bash
if curl -sf -H "Authorization: token $T" "$API/releases/tags/v$V" >/dev/null; then
  echo "version $V already published"; exit 0
fi
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d51-q1", "type": "mcq",
    "prompt": "Two builds of the same commit give tarballs with different checksums. Which cause is the most likely in a plain 'tar czf'?",
    "options": [
      {"id": "a", "text": "Embedded timestamps, owner ids, file order and the gzip header differ between builds"},
      {"id": "b", "text": "The source code changed by itself"},
      {"id": "c", "text": "SHA-256 is not deterministic"},
      {"id": "d", "text": "Tarballs cannot be created twice"}
    ],
    "correct": "a",
    "explanation": "Archive metadata is part of the bytes. Fix the order, owner and times and use gzip -n, and the output becomes a function of the content only." },
  { "id": "d51-q2", "type": "mcq",
    "prompt": "A hotfix changes one line, but the team forgot to bump the version and the pipeline would publish over 1.4.2. What should the pipeline do?",
    "options": [
      {"id": "a", "text": "Refuse or skip: a published version is immutable, the change needs a new version number"},
      {"id": "b", "text": "Overwrite 1.4.2 silently so users get the fix"},
      {"id": "c", "text": "Delete all older releases first"},
      {"id": "d", "text": "Publish under the name 'latest' only and delete 1.4.2"}
    ],
    "correct": "a",
    "explanation": "People and systems pinned 1.4.2 and its checksum. Overwriting breaks that trust. A new version (1.4.3) delivers the fix and keeps the history honest." }
] }
```
