---
kind: lesson
id_key: 100-days/day-54/lesson
course: 100-days-of-devops
section: day-54-release-automation
section_title: "Day 54: Release automation"
section_position: 64
title: "Day 54: Semantic versions, tags and a generated changelog"
position: 0
estimated_minutes: 60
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
    D=/home/labuser/work/day-54
    mkdir -p "$D/.orig"
    ci-up >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      ci-repo release-lab "$D/release-lab" >/dev/null
      cd "$D/release-lab"
      export GIT_AUTHOR_NAME=Seed GIT_AUTHOR_EMAIL=seed@lab.local GIT_COMMITTER_NAME=Seed GIT_COMMITTER_EMAIL=seed@lab.local
      n=0
      c() { n=$((n+1)); export GIT_AUTHOR_DATE="2026-01-0${n}T10:00:00Z" GIT_COMMITTER_DATE="2026-01-0${n}T10:00:00Z"; echo "$n $1" >> history.txt; git add -A; git commit -q -m "$1"; }
      printf '# release-lab\n' > README.md
      c "feat: initial api"
      c "fix: correct a typo in the greeting"
      git tag v1.2.0
      c "feat(search): add fuzzy matching"
      c "fix: return 404 for unknown id"
      c "docs: update the readme"
      c "refactor(api)!: rename /v1/items to /v1/things"
      mkdir -p release .gitea/workflows
      git push -q origin main
      git push -q origin v1.2.0
      git rev-parse HEAD > "$D/.orig/seed-sha"
      cat > "$D/README.txt" <<'EOF'
    Repository: release-lab/. History follows the Conventional Commits style: type(scope)!: description.
    The last release is the tag v1.2.0; four commits came after it. Scripts go in release/, the workflow in .gitea/workflows/.
    Release API: POST /api/v1/repos/student/release-lab/releases {"tag_name","name","body"}
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: next-version
    title: Compute the next semantic version from the commit history
    points: 30
    is_stateful: true
    description: |
      Write `release/next-version.sh` (executable), run from inside a git repository. It looks at the commits since the **highest** version tag (tags look like `v1.2.3`; pick by version order, `git tag --sort=-v:refname --list 'v[0-9]*'`) and prints the next version **without** the `v`:

      - a commit whose subject has `!` before the colon (`feat!: ...`, `refactor(api)!: ...`) or whose message contains a line starting `BREAKING CHANGE:` makes it a **major** release;
      - otherwise any `feat` commit (`feat: ...` or `feat(scope): ...`) makes it **minor**;
      - otherwise any `fix` commit makes it **patch**;
      - otherwise nothing is released: print nothing and exit with status 3.

      Without any tag the base is `0.0.0`. A `!:` inside the *description* of a commit (not right after the type and scope) is not a breaking marker. Commit and push the script.
    verification_script: |
      R=release-lab; D=/home/labuser/work/day-54
      cd $D/$R
      [ -x release/next-version.sh ] || { echo "release/next-version.sh must exist and be executable"; exit 1; }
      [ -z "$(git status --porcelain release/next-version.sh)" ] || { echo "commit release/next-version.sh"; exit 1; }
      git fetch -q origin; git diff --quiet origin/main -- release/next-version.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
      S=$(readlink -f release/next-version.sh); T=$(mktemp -d); trap 'rm -rf $T' EXIT
      export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@l GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@l
      scenario() { # name expected_output expected_rc ; stdin lines: "tag X" or a commit message (use \n for newlines)
        local name=$1 want=$2 wrc=$3; local r=$T/$name; rm -rf $r; git init -q $r; (cd $r; local n=0
          while IFS= read -r line; do
            case "$line" in "tag "*) git tag "${line#tag }";; *) n=$((n+1)); export GIT_COMMITTER_DATE="2026-02-01T10:00:0${n}Z" GIT_AUTHOR_DATE="2026-02-01T10:00:0${n}Z"; echo $n >> f; git add f; git commit -q -m "$(printf '%b' "$line")";; esac
          done)
        got=$(cd $r && timeout 5 bash $S 2>/dev/null); rc=$?
        [ "$got" = "$want" ] && [ $rc = $wrc ] || { echo "scenario '$name': expected output '$want' with exit $wrc, got '$got' with exit $rc"; exit 1; }; }
      scenario patch 1.2.1 0 <<'EOF'
      feat: start
      tag v1.2.0
      fix: a bug
      docs: words
      EOF
      scenario minor 1.3.0 0 <<'EOF'
      chore: start
      tag v1.2.0
      fix: a bug
      feat(ui): a button
      EOF
      scenario major-bang 2.0.0 0 <<'EOF'
      chore: start
      tag v1.2.3
      feat: x
      fix(api)!: change the answer
      EOF
      scenario major-footer 2.0.0 0 <<'EOF'
      chore: start
      tag v1.2.3
      fix: x\n\nBREAKING CHANGE: the format changed
      EOF
      scenario nothing "" 3 <<'EOF'
      chore: start
      tag v1.2.0
      chore: tidy
      docs: more words
      EOF
      scenario notag 0.1.0 0 <<'EOF'
      feat: first
      fix: second
      EOF
      scenario versionsort 1.10.1 0 <<'EOF'
      chore: start
      tag v1.9.0
      chore: middle
      tag v1.10.0
      fix: late
      EOF
      scenario fakebang 1.3.0 0 <<'EOF'
      chore: start
      tag v1.2.0
      feat: support a!: marker in text
      EOF
      scenario latertag 1.11.0 0 <<'EOF'
      chore: start
      tag v1.10.0
      feat: x
      tag v1.9.1
      fix: y
      EOF
      cd $D/$R; [ "$(bash release/next-version.sh)" = 2.0.0 ] || { echo "on the real repository (v1.2.0 plus a breaking commit) the answer should be 2.0.0"; exit 1; }
    hint_context: |
      Hint 1: `last=$(git tag --sort=-v:refname --list 'v[0-9]*' | head -n 1)`; with no tag use `0.0.0` and read all commits, otherwise `git log "$last"..HEAD`.
      Hint 2: `git log --format=%B%x00 range` gives full messages; or loop over `git log --format=%s range` for subjects and grep the bodies separately. A breaking subject matches `^[a-z]+(\([^)]*\))?!:`.
      Hint 3: split the version with `IFS=. read -r major minor patch <<< "${last#v}"` and compute with `$((...))`. End with `exit 3` when nothing qualifies.
    explanation_context: |
      Semantic versioning turns a version number into a statement: major means "something you relied on broke", minor "new capability, nothing broke", patch "fixes only". Deriving it from commit messages (Conventional Commits) makes the number follow what actually changed instead of someone's mood on release day, and a pipeline can do it without human input. The rules have sharp edges: version order is not text order (1.10 comes after 1.9), the breaking marker only counts in its exact place, and "no releasable change" is a valid outcome that must not produce a number. The check builds eight small repositories and compares the exact output and exit status for each.
    solution_script: |
      R=release-lab; D=/home/labuser/work/day-54
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p release
      cat > release/next-version.sh <<'EOF'
      #!/bin/bash
      # Next semantic version from Conventional Commits since the highest v* tag.
      last=$(git tag --sort=-v:refname --list 'v[0-9]*' | head -n 1)
      if [ -n "$last" ]; then range="$last..HEAD"; base=${last#v}; else range=HEAD; base=0.0.0; fi
      IFS=. read -r major minor patch <<< "$base"
      bump=none
      while IFS= read -r -d '' msg; do
        msg=${msg#$'\n'}
        subject=${msg%%$'\n'*}
        if [[ "$subject" =~ ^[a-z]+(\([^\)]*\))?!: ]] || grep -q '^BREAKING CHANGE:' <<< "$msg"; then bump=major
        elif [[ "$subject" =~ ^feat(\([^\)]*\))?: ]] && [ "$bump" != major ]; then bump=minor
        elif [[ "$subject" =~ ^fix(\([^\)]*\))?: ]] && [ "$bump" = none ]; then bump=patch
        fi
      done < <(git log --format=%B%x00 "$range")
      case $bump in
        major) echo "$((major + 1)).0.0";;
        minor) echo "$major.$((minor + 1)).0";;
        patch) echo "$major.$minor.$((patch + 1))";;
        *) exit 3;;
      esac
      EOF
      chmod +x release/next-version.sh
      git add -A; git commit -qm "release: compute the next version"; git push -q origin main
  - id_key: changelog
    title: Generate release notes from the commits
    points: 30
    is_stateful: true
    description: |
      Write `release/changelog.sh` (executable), run from inside a git repository: `release/changelog.sh VERSION [FROM_TAG]`. It prints the release notes for the commits in `FROM_TAG..HEAD` (when `FROM_TAG` is empty or missing: since the highest `v*` tag, or all commits without any tag) in this exact Markdown format:

      ```
      ## VERSION

      ### Breaking changes
      - **scope:** description (abc1234)

      ### Features
      - description (abc1234)

      ### Fixes
      - description (abc1234)
      ```

      - Sections appear in that order and **only when they have entries**; one blank line between blocks, nothing after the last entry.
      - Breaking = subject with `!` before the colon (or a `BREAKING CHANGE:` line in the message); features = `feat`, fixes = `fix`. Every other type (docs, chore, refactor without `!`...) is left out. A breaking commit appears only under Breaking changes.
      - An entry is the description after `type(scope)!: `; with a scope it is written `**scope:** description`. The suffix is the 7 character short hash. Entries are in commit order, oldest first.

      Commit and push the script.
    verification_script: |
      R=release-lab; D=/home/labuser/work/day-54
      cd $D/$R
      [ -x release/changelog.sh ] || { echo "release/changelog.sh must exist and be executable"; exit 1; }
      [ -z "$(git status --porcelain release/changelog.sh)" ] || { echo "commit release/changelog.sh"; exit 1; }
      git fetch -q origin; git diff --quiet origin/main -- release/changelog.sh 2>/dev/null || { echo "push your commit to origin main"; exit 1; }
      S=$(readlink -f release/changelog.sh); T=$(mktemp -d); trap 'rm -rf $T' EXIT
      cat > $T/ref.py <<'PY'
      import subprocess, re, sys
      version, frm = sys.argv[1], sys.argv[2]
      def git(*a): return subprocess.run(["git", *a], capture_output=True, text=True).stdout
      if not frm:
          tags = git("tag", "--sort=-v:refname", "--list", "v[0-9]*").split()
          frm = tags[0] if tags else ""
      rng = [frm + "..HEAD"] if frm else ["HEAD"]
      raw = git("log", "--reverse", "--format=%h%x1f%B%x1e", "--abbrev=7", *rng)
      sec = {"b": [], "f": [], "x": []}
      for rec in raw.split("\x1e"):
          if not rec.strip(): continue
          h, msg = rec.strip("\n").split("\x1f", 1)
          subj = msg.split("\n")[0]
          m = re.match(r"^([a-z]+)(?:\(([^)]*)\))?(!)?: (.*)$", subj)
          if not m: continue
          typ, scope, bang, desc = m.groups()
          item = ("**%s:** " % scope if scope else "") + desc + " (%s)" % h
          if bang or re.search(r"^BREAKING CHANGE:", msg, re.M): sec["b"].append(item)
          elif typ == "feat": sec["f"].append(item)
          elif typ == "fix": sec["x"].append(item)
      out = ["## " + version]
      for k, title in (("b", "Breaking changes"), ("f", "Features"), ("x", "Fixes")):
          if sec[k]: out.append("### " + title + "\n" + "\n".join("- " + i for i in sec[k]))
      print("\n\n".join(out))
      PY
      export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@l GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@l
      check() { # name from_arg ; commits on stdin
        local name=$1 frm=$2; local r=$T/$name; rm -rf $r; git init -q $r; (cd $r; local n=0
          while IFS= read -r line; do
            case "$line" in "tag "*) git tag "${line#tag }";; *) n=$((n+1)); export GIT_COMMITTER_DATE="2026-02-01T10:00:0${n}Z" GIT_AUTHOR_DATE="2026-02-01T10:00:0${n}Z"; echo $n >> f; git add f; git commit -q -m "$(printf '%b' "$line")";; esac
          done)
        want=$(cd $r && python3 $T/ref.py 9.9.9 "$frm"); got=$(cd $r && timeout 5 bash $S 9.9.9 "$frm" 2>&1)
        [ "$got" = "$want" ] || { echo "scenario '$name' differs."; echo "--- expected"; echo "$want"; echo "--- got"; echo "$got"; exit 1; }; }
      check mixed v1.0.0 <<'EOF'
      chore: start
      tag v1.0.0
      feat(search): add fuzzy matching
      fix: return 404 for unknown id
      docs: update the readme
      refactor(api)!: rename items
      feat: plain feature
      fix(core): handle nulls
      EOF
      check onlyfixes "" <<'EOF'
      feat: before
      tag v1.0.0
      fix: one
      chore: two
      fix(x): three
      EOF
      check footer v1.0.0 <<'EOF'
      chore: start
      tag v1.0.0
      fix: tweak\n\nBREAKING CHANGE: output format changed
      feat: shiny
      EOF
      check notag "" <<'EOF'
      feat: first
      fix: second
      perf: faster
      EOF
      check explicitfrom v1.0.0 <<'EOF'
      feat: a
      tag v1.0.0
      fix: b
      tag v1.1.0
      feat: c
      EOF
      check lookalike "" <<'EOF'
      chore: start
      feature: not a feat
      fixture: not a fix
      fixup! squash me
      feat: real feature
      fix: real fix
      EOF
      cd $D/$R; git fetch -q --tags origin
      want=$(python3 $T/ref.py 2.0.0 v1.2.0); got=$(bash release/changelog.sh 2.0.0 v1.2.0 2>&1)
      [ "$got" = "$want" ] || { echo "the real repository gives different notes."; echo "--- expected"; echo "$want"; echo "--- got"; echo "$got"; exit 1; }
    hint_context: |
      Hint 1: `git log --reverse --format='%h%x1f%s%x1f%b%x1e' "$range"` gives short hash, subject and body per commit; `--abbrev=7` fixes the hash length.
      Hint 2: match the subject with a bash regex: `[[ $subject =~ ^([a-z]+)(\(([^\)]*)\))?(!)?:\ (.*)$ ]]`; the groups are in `BASH_REMATCH`. Collect entries into three variables (or arrays) and print the sections afterwards.
      Hint 3: print a block only when its collection is not empty, separate blocks with one blank line, and do not print a blank line after the last block. Use `sort` nowhere: the order is the commit order.
    explanation_context: |
      A changelog is the second thing a release pipeline can derive from commit messages. Generated notes cannot be forgotten and cannot disagree with the history, but they are only as good as the messages, which is why teams enforce the message format in review or in CI. The script reads structured text (subject, scope, breaking marker) and writes structured text, so it is a good candidate for a test with fixtures: the check builds repositories with mixed histories, a breaking footer, a missing tag and an explicit start tag, and compares your output character by character with a reference.
    solution_script: |
      R=release-lab; D=/home/labuser/work/day-54
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p release
      cat > release/changelog.sh <<'EOF'
      #!/bin/bash
      # release/changelog.sh VERSION [FROM_TAG]: Markdown release notes from Conventional Commits.
      version=$1; from=${2:-}
      if [ -z "$from" ]; then from=$(git tag --sort=-v:refname --list 'v[0-9]*' | head -n 1); fi
      if [ -n "$from" ]; then range="$from..HEAD"; else range=HEAD; fi
      breaking=; feats=; fixes=
      while IFS= read -r -d $'\x1e' rec; do
        rec=${rec#$'\n'}
        [ -n "$rec" ] || continue
        hash=${rec%%$'\x1f'*}; msg=${rec#*$'\x1f'}
        subject=${msg%%$'\n'*}
        [[ "$subject" =~ ^([a-z]+)(\(([^\)]*)\))?(!)?:\ (.*)$ ]] || continue
        type=${BASH_REMATCH[1]}; scope=${BASH_REMATCH[3]}; bang=${BASH_REMATCH[4]}; desc=${BASH_REMATCH[5]}
        item="- "; [ -n "$scope" ] && item+="**$scope:** "; item+="$desc ($hash)"
        if [ -n "$bang" ] || grep -q '^BREAKING CHANGE:' <<< "$msg"; then breaking+="$item"$'\n'
        elif [ "$type" = feat ]; then feats+="$item"$'\n'
        elif [ "$type" = fix ]; then fixes+="$item"$'\n'
        fi
      done < <(git log --reverse --abbrev=7 --format='%h%x1f%B%x1e' "$range")
      out="## $version"
      [ -n "$breaking" ] && out+=$'\n\n'"### Breaking changes"$'\n'"${breaking%$'\n'}"
      [ -n "$feats" ] && out+=$'\n\n'"### Features"$'\n'"${feats%$'\n'}"
      [ -n "$fixes" ] && out+=$'\n\n'"### Fixes"$'\n'"${fixes%$'\n'}"
      printf '%s\n' "$out"
      EOF
      chmod +x release/changelog.sh
      git add -A; git commit -qm "release: generate the changelog"; git push -q origin main
  - id_key: release-on-tag
    title: Publish a release with notes when a tag is pushed
    points: 30
    is_stateful: true
    verify_timeout_seconds: 110
    description: |
      Add `.gitea/workflows/release.yml` that runs when a tag matching `v*` is pushed, with `permissions: contents: write`. One job `release` checks the code out with the **full history** (`fetch-depth: 0`), finds the previous tag (`git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^"`), builds the notes with `release/changelog.sh "${TAG#v}" "$PREV"` and creates the release through the API with the tag as name and the notes as the body (build the JSON with `jq -n --arg ...`).

      Then tag the current commit with the version that `release/next-version.sh` reports (it is `v2.0.0` for this history), push the workflow and then the tag, and wait for the run.
    verification_script: |
      R=release-lab; D=/home/labuser/work/day-54
      ci-up >/dev/null 2>&1 || { echo "the lab CI is not running: run ci-up"; exit 1; }
      cd $D/$R
      python3 - <<'PY' || exit 1
      import yaml, sys
      try: d = yaml.safe_load(open(".gitea/workflows/release.yml"))
      except Exception: print("cannot read .gitea/workflows/release.yml"); sys.exit(1)
      on = d.get(True, d.get("on", {}))
      tags = (on.get("push") or {}).get("tags") if isinstance(on, dict) else None
      if not tags or not any(str(t).startswith("v") for t in ([tags] if isinstance(tags, str) else tags)): print("trigger on push of tags matching v*"); sys.exit(1)
      perm = d.get("permissions") or (d.get("jobs", {}).get("release") or {}).get("permissions") or {}
      if perm.get("contents") != "write": print("permissions: contents: write is required to create a release"); sys.exit(1)
      txt = open(".gitea/workflows/release.yml").read()
      if "changelog.sh" not in txt or "fetch-depth" not in txt: print("the job must check out the full history and call release/changelog.sh"); sys.exit(1)
      import re
      rj = (d.get("jobs") or {}).get("release") or {}
      run = re.sub(r"(^|\s)#.*", "", " ".join(str(x.get("run", "")) for x in rj.get("steps", [])))
      if not all(w in run for w in ("changelog.sh", "curl", "/releases")): print("the release job must run release/changelog.sh and create the release with curl through the API (/releases)"); sys.exit(1)
      PY
      git fetch -q origin --tags --force; [ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || { echo "push your commits to origin main"; exit 1; }
      [ "$(git rev-parse 'v2.0.0^{commit}' 2>/dev/null)" = "$(git rev-parse HEAD)" ] || { echo "tag v2.0.0 must point at the current commit and be pushed"; exit 1; }
      ci-curl -sf http://127.0.0.1:3300/api/v1/repos/student/$R/releases/tags/v2.0.0 >/dev/null || { echo "release v2.0.0 does not exist yet: wait for the run or check ci-status release-lab"; exit 1; }
      # Proof the PIPELINE makes releases: push a copy of your repo plus a brand-new tag to a throwaway repo and
      # wait for ITS run. A release made by hand in release-lab cannot appear there.
      U=http://127.0.0.1:3300; X=probe-$(date +%s)-$RANDOM; T=$(mktemp -d)
      trap 'ci-curl -s -X DELETE $U/api/v1/repos/student/$X >/dev/null 2>&1; rm -rf $T' EXIT
      ci-curl -sf -H 'Content-Type: application/json' -X POST $U/api/v1/user/repos -d "{\"name\":\"$X\",\"default_branch\":\"main\"}" >/dev/null || { echo "verifier: cannot create the throwaway repo"; exit 1; }
      git clone -q "$D/$R" $T/w && cd $T/w || exit 1
      git fetch -q origin --tags --force
      git tag -l 'v[0-9]*' --points-at HEAD | xargs -r git tag -d >/dev/null
      PV=7.$RANDOM.$((RANDOM+1)); TAG=v$PV
      echo "$PV" > probe.txt; git add probe.txt; git commit -qm "feat: probe $PV"; git tag $TAG
      PREV=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)
      want=$(bash release/changelog.sh "$PV" "$PREV")
      git remote add probe $U/student/$X.git
      git push -q probe HEAD:refs/heads/main || { echo "verifier: cannot push the throwaway repo"; exit 1; }
      OLD=$(git tag -l 'v[0-9]*' | grep -vx "$TAG" | sed 's#^#refs/tags/#'); [ -z "$OLD" ] || git push -q probe $OLD
      sleep 1; git push -q probe refs/tags/$TAG || { echo "verifier: cannot push the tag"; exit 1; }
      sleep 3
      ci-wait $X 90 || { echo "the release workflow did not finish for the new tag $TAG"; exit 1; }
      ci-latest $X | jq -e '[.runs[]|select(.path|test("release.yml"))]|length>=1 and all(.[]; .conclusion=="success")' >/dev/null || { echo "the release workflow failed or did not run for the new tag $TAG (a copy of your repo): it must work for any tag"; exit 1; }
      REL=$(ci-curl -sf $U/api/v1/repos/student/$X/releases/tags/$TAG) || { echo "pushing the new tag $TAG created no release: the pipeline must create it from the tag"; exit 1; }
      [ "$(echo "$REL" | jq -r .body)" = "$want" ] || { echo "the release notes differ from release/changelog.sh $PV $PREV."; echo "--- release body"; echo "$REL" | jq -r .body; echo "--- expected"; echo "$want"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: trigger: `on:` then `push:` then `tags: ['v*']`. The job needs `uses: actions/checkout@v4` with `with: fetch-depth: 0`, otherwise the tags and history are missing.
      Hint 2: the tag name is `${{ github.ref_name }}`; pass it to the script through `env: TAG:`. JSON body: `jq -n --arg t "$TAG" --arg b "$NOTES" '{tag_name:$t,name:$t,body:$b}'`, then `curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" -d @-` with `T` and `API` as on day 51.
      Hint 3: `git tag v2.0.0 && git push origin main v2.0.0`: push the branch with the workflow first (or together), the tag run needs the workflow file in the tagged commit.
    explanation_context: |
      Release automation closes the loop: a tag is the human decision ("this commit is 2.0.0"), everything else is derived. The pipeline reads the tag, finds the previous one, generates the notes and publishes them, so a release takes one command and looks the same every time. The full history is needed because a shallow checkout has no previous tag to compare with. Build JSON with a tool (`jq --arg`) rather than string concatenation: notes contain quotes and newlines. The check compares the stored release body with the output of your own script and requires that the pipeline, not you, created the release.
    solution_script: |
      R=release-lab; D=/home/labuser/work/day-54
      cd $D/$R
      git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
      mkdir -p .gitea/workflows
      cat > .gitea/workflows/release.yml <<'EOF'
      name: release
      on:
        push:
          tags: ['v*']
      permissions:
        contents: write
      jobs:
        release:
          runs-on: ubuntu-latest
          steps:
            - uses: actions/checkout@v4
              with:
                fetch-depth: 0
            - name: publish release
              env:
                T: ${{ secrets.GITHUB_TOKEN }}
                API: ${{ github.server_url }}/api/v1/repos/${{ github.repository }}
                TAG: ${{ github.ref_name }}
              run: |
                PREV=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)
                NOTES=$(release/changelog.sh "${TAG#v}" "$PREV")
                jq -n --arg t "$TAG" --arg b "$NOTES" '{tag_name:$t,name:$t,body:$b}' \
                  | curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" -d @-
                echo "released $TAG"
      EOF
      git add -A; git commit -qm "ci: release on tag" || true
      git push -q origin main
      API=http://127.0.0.1:3300/api/v1/repos/student/$R
      ci-curl -s -X DELETE $API/releases/tags/v2.0.0 >/dev/null
      git push -q origin :refs/tags/v2.0.0 2>/dev/null || true
      git tag -f v2.0.0 >/dev/null
      sleep 1
      git push -q -f origin v2.0.0
      for _ in $(seq 1 60); do ci-curl -sf $API/releases/tags/v2.0.0 >/dev/null && break; sleep 1; done
      sleep 2
---

A release should be boring: one decision (this commit is the release), everything else mechanical. Semantic versioning and a regular commit message format make that possible, because the version number and the release notes can be computed from the history. The repository is `release-lab`; its history uses the **Conventional Commits** format: `type(scope)!: description`.

## Semantic versions from commits

A version `MAJOR.MINOR.PATCH` is a promise: **major** means something you relied on changed incompatibly, **minor** adds capability compatibly, **patch** only fixes. With conventional commits the rules are mechanical:

| in the commits since the last tag | next version |
|---|---|
| `!` before the colon, or a `BREAKING CHANGE:` line | major |
| a `feat` | minor |
| a `fix` | patch |
| only docs, chore, refactor... | no release |

```bash
git tag --sort=-v:refname --list 'v[0-9]*' | head -n 1    # the highest version tag, in version order
git log v1.2.0..HEAD --format=%B%x00                       # full messages since that tag, NUL separated
```

Sort tags by version (`-v:refname`), not as text: `v1.10.0` is newer than `v1.9.0`. Treat "nothing to release" as a real answer (exit status 3 here) so a pipeline can stop cleanly.

[[lab-task:1]]

## A changelog from the same history

The notes for a release are the same commits, grouped for readers: breaking changes first (they need attention), then features, then fixes; everything else is noise for users. Include the short hash so every line can be traced, and the scope in bold when there is one. Because a script generates the text, it is the same every release and can be tested with fixtures like any other code.

```
## 2.0.0

### Breaking changes
- **api:** rename /v1/items to /v1/things (3f2a1bc)

### Features
- **search:** add fuzzy matching (9d4e7a0)
```

[[lab-task:2]]

## Tag in, release out

Pushing a tag is the trigger: the workflow runs for `v*` tags, checks out the **full history** (the previous tag and its commits must be present), asks the changelog script for the notes between the previous tag and this one, and creates the release through the API. The job needs `contents: write` and nothing more (day 52). Build the request body with `jq --arg`, never by pasting text into JSON.

```bash
git tag v2.0.0
git push origin main v2.0.0
```

A tag is cheap to create and expensive to take back once people have fetched it: protect release tags in the repository settings, and never move one. If a release is wrong, publish the next version.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d54-q1", "type": "mcq",
    "prompt": "Since tag v1.4.2 the history contains: 'fix: x', 'docs: y', 'feat(api): z'. What is the next version under semantic versioning with conventional commits?",
    "options": [
      {"id": "a", "text": "1.5.0: a feature is a minor change and outweighs the fix"},
      {"id": "b", "text": "1.4.3: the first change in the list is a fix"},
      {"id": "c", "text": "2.0.0: any new feature is a major change"},
      {"id": "d", "text": "1.4.2: docs commits block releases"}
    ],
    "correct": "a",
    "explanation": "The highest-impact change decides: breaking beats feature beats fix. Docs and chores never trigger a release by themselves." },
  { "id": "d54-q2", "type": "mcq",
    "prompt": "The release job finds no previous tag and creates empty release notes. The workflow uses the default checkout. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "The default checkout is shallow (one commit, no tags), so there is no history to compare; fetch the full history with fetch-depth: 0"},
      {"id": "b", "text": "Tags cannot be read in a pipeline"},
      {"id": "c", "text": "Release notes can only be written by hand"},
      {"id": "d", "text": "The tag is too new"}
    ],
    "correct": "a",
    "explanation": "A shallow clone contains just the tip commit. Anything that compares with older commits or tags needs the full history." }
] }
```
