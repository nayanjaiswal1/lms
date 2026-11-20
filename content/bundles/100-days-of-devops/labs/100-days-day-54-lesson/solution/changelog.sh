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
