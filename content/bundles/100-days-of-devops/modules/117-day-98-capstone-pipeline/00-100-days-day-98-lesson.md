---
kind: lesson
stable_key: 100-days/day-98/lesson
course: 100-days-of-devops
section: day-98-capstone-pipeline
section_title: 'Day 98: Capstone, build the pipeline'
section_position: 117
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 98: Capstone part 1, build the delivery pipeline'
estimated_minutes: 60
source:
  - original
---

The last three days put the whole course together. You are handed a small service and you build everything around it: the pipeline that checks, packages and reports (today), the deployment and observation (day 99) and the incident that tests all of it (day 100). Each day starts from a clean environment seeded with the previous day's result, so mistakes cannot carry over. Work in `/home/labuser/work/day-98/app/`.

## Automated checks

A delivery pipeline turns a commit into something you can ship, and the first stages are cheap automated checks: **lint** (syntax and style rules, found without running the program) and **tests** (the program's behaviour). Put them behind one name each so people and CI run the same thing. `make` is the oldest tool for this and is on every machine; its targets are just named commands.

```make
.PHONY: lint test
lint:
	@python3 -m py_compile main.py test_app.py
test:
	@python3 -m unittest -q
```

A recipe line starts with a tab. `.PHONY` tells make these names are not files. A check that cannot fail is useless, so test your checks against deliberately broken code.

[[lab-task:1]]

## Build once, ship the same bytes

The **build** stage produces the artifact: the single file that is deployed to every environment. Build once, deploy that file everywhere, and record its checksum so every later stage can prove it is the same file. Make the build **reproducible**: same source in, same bytes out. The usual enemies are timestamps, user ids and the order in which files are listed.

```bash
tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-1.0.0.tar.gz
cd dist && sha256sum app-1.0.0.tar.gz > app-1.0.0.sha256
```

The version in the file name comes from the `VERSION` file, the single source of truth, so a release is a one line change. Package only what runs: tests and build files stay out of the archive.

[[lab-task:2]]

## Fail fast and report

The pipeline is the three stages in order. **Fail fast**: the first failure stops everything, and nothing downstream runs. Start every run clean so an old artifact can never be mistaken for a new one, and write a short report, because someone will read it at 3 a.m.

```make
ci:
	@rm -rf dist ci-report.txt
	@if $(MAKE) -s lint >/dev/null 2>&1; then echo "lint ok" >> ci-report.txt; \
	 else printf 'lint FAILED\ntest skipped\nbuild skipped\n' >> ci-report.txt; exit 1; fi
```

CI services (GitHub Actions, GitLab CI, Jenkins) run commands like this one on every push. Keep the logic in the repository, in a file you can run locally, and let the CI configuration only call it.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d98-q1", "type": "mcq",
    "prompt": "Why should the pipeline build the artifact once and deploy that same file to every environment?",
    "options": [
      {"id": "a", "text": "What you tested is then exactly what runs in production; rebuilding per environment can produce different bytes"},
      {"id": "b", "text": "Building is expensive and should be avoided at all costs"},
      {"id": "c", "text": "Artifacts cannot be rebuilt"},
      {"id": "d", "text": "Each environment needs its own source code"}
    ],
    "correct": "a",
    "explanation": "A promoted artifact carries its test results with it. A rebuild in production is a different, untested artifact even from the same commit." },
  { "id": "d98-q2", "type": "mcq",
    "prompt": "A `make ci` target ignores errors with a leading minus on each recipe line and always builds. What is the effect?",
    "options": [
      {"id": "a", "text": "An artifact is produced even when lint or tests fail, so broken code can reach deployment"},
      {"id": "b", "text": "The pipeline gets faster and safer"},
      {"id": "c", "text": "Nothing; make ignores the minus"},
      {"id": "d", "text": "The tests run twice"}
    ],
    "correct": "a",
    "explanation": "Fail-fast exists so that nothing downstream runs after a failure. Ignoring errors removes the gate." }
] }
```
