`build.yml` uses `actions/checkout@main`: a **moving** reference. Whoever controls that repository can change what your pipeline runs, silently.

Pin it to the commit that the tag `v4` of the lab's `actions/checkout` points at: `uses: actions/checkout@<40 hex characters>`. Put `# v4` as a comment after it so humans can read it. Commit, push and wait for a green run.
