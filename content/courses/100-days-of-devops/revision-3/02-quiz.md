---
kind: quiz
id_key: 100-days/revision-3/quiz
course: 100-days-of-devops
section: revision-3
section_title: Revision & Test 3
section_position: 18
title: "Test 3: Git basics, branches, merging, conflicts, recovery"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "You ran `git add report.txt`, then edited report.txt again and committed. Which statement is true?"
    options:
      - text: "The commit holds the version from when you ran git add; the later edit is still unstaged"
        correct: true
      - text: "The commit holds the latest file on disk"
      - text: "Git refuses to commit"
      - text: "Both versions are committed"
    explanation: "A commit snapshots the index, which was last updated by git add."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "What does `git branch release/2.0 v2.0` do, assuming v2.0 is a tag?"
    options:
      - text: "Creates a branch at the tagged commit without switching to it"
        correct: true
      - text: "Switches to the tag"
      - text: "Renames the tag to a branch"
      - text: "Merges the tag into the current branch"
    explanation: "The second argument is the start point. git branch only creates the label; git switch would move to it."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A teammate already pulled your feature branch. You want it on top of the latest main. Which is the safest approach?"
    options:
      - text: "Merge main into the branch, because that adds commits instead of rewriting shared ones"
        correct: true
      - text: "Rebase and force-push silently"
      - text: "Delete the branch and recreate it with the same name"
      - text: "git reset --hard main"
    explanation: "Rebase replaces commits; anyone holding the old ones ends up with diverged history. A merge keeps them intact."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "After `git merge --squash feature/x` and a commit, `git branch -d feature/x` complains it is not merged. Why?"
    options:
      - text: "The squash commit contains the changes but not the branch's commits, so git cannot see them as merged"
        correct: true
      - text: "Squash merges always fail"
      - text: "Branch names with a slash are protected"
      - text: "You must push first"
    explanation: "Git decides by commit reachability. A squash creates a new commit, so use -D after checking the work is in main."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "In the middle of a merge conflict you want to keep the whole file as it is on the branch you are merging in. Which command?"
    options:
      - text: "git checkout --theirs FILE, then git add FILE"
        correct: true
      - text: "git checkout --ours FILE, then git add FILE"
      - text: "git reset --hard, then git merge again"
      - text: "git stash"
    explanation: "In a merge, theirs is the incoming branch and ours is the current one. In a rebase the meaning is reversed."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which reset keeps your changes both in the files and staged, while moving the branch back?"
    options:
      - text: "git reset --soft"
        correct: true
      - text: "git reset --mixed"
      - text: "git reset --hard"
      - text: "git restore --staged"
    explanation: "--soft moves only the branch. --mixed unstages, --hard also overwrites files, and restore --staged touches only the index for given paths."
  - id_key: q7
    type: subjective
    difficulty: intermediate
    points: 4
    prompt: >-
      Scenario: it is late. You committed a database migration on main by accident, ran `git reset --hard HEAD~3` to clean up, and now realise one of the three
      removed commits contained a week of work. You have not pushed. You also have an unrelated edit in progress that you do not want to lose while you investigate.
      Describe step by step how you would protect the edit, find the lost commit, make sure it cannot disappear again, and bring it back into main in a way that suits
      a branch you share with a team. Name the git commands and explain why each is safe.
    multiple: false
    options: []
    explanation: "A strong answer stashes the in-progress edit (stash push -u -m), reads git reflog to find the commit before the reset, creates a branch or tag at that hash immediately (git branch rescued HASH), then restores it with a merge or cherry-pick (or reset main back to it if the branch was never shared), and finally pops the stash. It notes that the reflog is local, entries expire after weeks, and that rewriting shared history needs a revert instead."
---
