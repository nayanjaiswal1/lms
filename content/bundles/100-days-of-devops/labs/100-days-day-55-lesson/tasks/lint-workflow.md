`build.yml` does not run properly: look at `ci-status broken-pipe` (a job may never start, or the whole workflow may be ignored) and run `actionlint .gitea/workflows/build.yml`.

Fix **every** problem the linter reports, without removing a job: the jobs must still be `lint`, `test` (a matrix over `fast` and `slow`) and `package`, in that order of dependency (`test` needs `lint`, `package` needs `test`). The `test` job must print `mode=<fast or slow>`. Push, wait, and get a green run; `actionlint` must report nothing.
