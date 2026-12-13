---
kind: lesson
stable_key: 100-days/revision-11/lesson
course: 100-days-of-devops
section: revision-11
section_title: 'Revision & Test 11: days 51 to 55'
section_position: 66
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Revision 11: Publishing, pipeline security, deployment strategies, releases and debugging (days 51 to 55)'
estimated_minutes: 15
source:
  - original
---

The second half of the CI/CD block: shipping a package, protecting the pipeline, rolling out safely, automating releases and fixing broken workflows. Skim the recap, redo any lab you found slow, then take the test.

## Day 51: Build and publish

- A reproducible build gives the same bytes for the same input (sorted files, fixed owner and time, `gzip -n`), so checksums mean something. Build once, publish that artifact.
- Publishing is gated (`needs`, only a push to main) with the narrowest permissions (`contents: write` on that job only). Published versions are immutable: if it exists, skip; changes need a new version.

## Day 52: Pipeline security

- Pin third-party actions to a full commit SHA; tags and branches move. Give the job token `permissions: contents: read` and test it with a probe.
- Never paste untrusted text (`github.event...`, inputs, titles) into `run:`; pass it through `env:` and quote it in the shell.

## Day 53: Deployment strategies

- Rolling: one server at a time, health check each, restore and stop on failure. Blue-green: deploy to the idle environment, switch atomically (`ln -s` + `mv -T`), rollback is the switch back.
- Canary: widen traffic in steps (10, 50, 100 percent) with an automatic abort on a numeric threshold; compare numbers as numbers.

## Day 54: Release automation

- Semantic version from Conventional Commits: breaking (`!` or `BREAKING CHANGE:`) is major, `feat` minor, `fix` patch, else no release. Order tags by version, not text.
- A tag push triggers the release job: full history (`fetch-depth: 0`), previous tag, generated notes, release created by the API with a JSON body built by `jq --arg`.

## Day 55: Debugging pipelines

- Method: state the symptom, locate job and step, read from the first error, reproduce locally, change one thing. Lint workflows with `actionlint` before pushing.
- A pipeline `a | b` takes the status of `b`: use `pipefail`. Values reach other jobs only through `$GITHUB_OUTPUT`, job `outputs:` and `needs.<job>.outputs`.
