#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-13
mkdir -p "$D"
git config --global user.name "Dev Student"
git config --global user.email "student@mindforge.dev"
git config --global init.defaultBranch main
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/site"
  git init -q -b main "$D/site"
  cd "$D/site"
  n=0
  commit() { # message: fixed identity and dates so hashes are reproducible
    n=$((n+1))
    export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
    export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
    export GIT_AUTHOR_DATE="2024-03-03T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-03T09:0$n:00+0000"
    git add -A
    git commit -q -m "$1"
  }
  echo "<h1>Home</h1>" > index.html;      commit "Add index"
  echo "body { margin: 0 }" > style.css;  commit "Add styles"
  git switch -q -c feature/ff
  echo "<h1>About</h1>" > about.html;     commit "Add about page"
  echo "<footer></footer>" > footer.html; commit "Add footer"
  git switch -q main
  git switch -q -c feature/a
  echo "<h1>Contact</h1>" > contact.html; commit "Add contact page"
  git switch -q main
  git switch -q -c feature/b
  echo "<h1>Blog</h1>" > blog.html;       commit "Add blog"
  echo "<rss></rss>" > rss.xml;           commit "Add RSS feed"
  git switch -q main
  git switch -q -c feature/c
  echo "query box" > search.txt;          commit "wip search 1"
  echo "results list" >> search.txt;      commit "wip search 2"
  echo "pagination" >> search.txt;        commit "wip search 3"
  git switch -q main
  touch "$D/.seeded"
fi
