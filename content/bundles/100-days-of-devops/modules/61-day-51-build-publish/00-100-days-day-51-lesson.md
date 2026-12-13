---
kind: lesson
stable_key: 100-days/day-51/lesson
course: 100-days-of-devops
section: day-51-build-publish
section_title: 'Day 51: Build and publish pipeline'
section_position: 61
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 51: Reproducible packages, checksums and an immutable release'
estimated_minutes: 55
source:
  - original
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
