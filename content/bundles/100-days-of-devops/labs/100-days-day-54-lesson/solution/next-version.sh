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
