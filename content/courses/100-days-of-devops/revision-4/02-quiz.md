---
kind: quiz
id_key: 100-days/revision-4/quiz
course: 100-days-of-devops
section: revision-4
section_title: Revision & Test 4
section_position: 24
title: "Test 4: Tags, hooks, branching, patches, bisect and history surgery"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Your library's public function `parse(text)` now requires a second argument, so existing callers break. The last release was 3.4.2. What is the next version?"
    options:
      - text: "4.0.0"
        correct: true
      - text: "3.5.0"
      - text: "3.4.3"
      - text: "3.4.2-rc.1"
    explanation: "A backward-incompatible change bumps MAJOR and resets MINOR and PATCH."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A teammate pulled your repo and reports that your pre-commit hook never runs for them, although it works for you. What is the best permanent fix?"
    options:
      - text: "Commit the hooks in a tracked folder and have everyone set core.hooksPath to it, and repeat the checks in CI"
        correct: true
      - text: "Email them the hook file"
      - text: "Rename the hook to pre-commit.sh"
      - text: "Commit the .git/hooks folder"
    explanation: "Git never transfers .git/hooks. A tracked folder with core.hooksPath is shareable and reviewable, and CI covers people who skip or bypass hooks."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "In a release-branch workflow you fixed a bug on release/2.1 after cutting it. Why must release/2.1 also be merged back into develop?"
    options:
      - text: "Otherwise the fix is missing from the next release built from develop"
        correct: true
      - text: "Otherwise main cannot be tagged"
      - text: "Git deletes unmerged release branches"
      - text: "Otherwise the version number is lost"
    explanation: "develop is the source of future releases. Anything fixed only on the release branch would silently disappear in the next one."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A contributor emails you a patch made with `git format-patch`. Why prefer `git am` over `git apply` followed by `git commit`?"
    options:
      - text: "am keeps the contributor as author with the original date and message"
        correct: true
      - text: "am works without a repository"
      - text: "apply cannot read diffs"
      - text: "am skips conflicts automatically"
    explanation: "A patch file carries authorship and message. am turns them into a commit; apply only changes files, so you would have to retype that information."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You run `git bisect run ./check.sh`. At one commit the code does not compile at all, so the test result means nothing. How should check.sh signal that?"
    options:
      - text: "Exit with status 125 so bisect skips the commit"
        correct: true
      - text: "Exit with status 0"
      - text: "Exit with status 1"
      - text: "Exit with status 255"
    explanation: "0 is good, 1 to 127 is bad, 125 means untestable and is skipped. Above 127 aborts the whole bisect."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You rewrote a private branch with `rebase -i` and lost a commit by mistake before pushing. Which tool lets you get it back?"
    options:
      - text: "git reflog, then branch or reset to the old tip"
        correct: true
      - text: "git bisect"
      - text: "git revert on the missing commit"
      - text: "git request-pull"
    explanation: "The reflog records where the branch pointed before the rebase, so the old commits stay reachable for weeks."
  - id_key: q7
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you maintain a service released from a shared main branch. Users report that version 2.3.0 returns wrong totals, and 2.2.0 was fine. There are 120 commits between the two
      tags, and a teammate suggests resetting main to 2.2.0 and force-pushing. Separately you discover that someone committed a database password in commit 40 of those 120.
      Describe how you would find the commit that broke totals, how you would repair main without breaking your teammates' clones, how you would ship and name the fix, and how you would handle
      the password. Name the git commands and explain why each choice is safe or unsafe for shared history.
    multiple: false
    options: []
    explanation: "A strong answer uses git bisect (start, bad v2.3.0, good v2.2.0, ideally bisect run with a test script and skip for unbuildable commits) to find the commit in about 7 steps; refuses reset plus force-push on shared history and uses git revert (a new commit) or a fix commit; bumps PATCH to 2.3.1 with a bump commit and an annotated tag, pushed explicitly, possibly via a hotfix branch from v2.3.0 merged to main and develop; and for the password first revokes and rotates it, because anything pushed is compromised, then optionally rewrites history with filter-repo or filter-branch, removes refs/original, expires the reflog and prunes, and coordinates a force-push with everyone re-cloning."
---
