---
kind: quiz
id_key: interview-prep-45/code-comeback/tooling-capstone
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — Tooling & Capstone
position: 15
estimated_minutes: 240
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 240
questions:
- id_key: d85-rebase-vs-merge
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 85 — Git.** Your feature branch is 4 commits ahead of `main`, and `main` has moved on. You have NOT pushed the branch and nobody else uses it. You want a linear history on `main` after the PR lands. What is the best move?'
  multiple: false
  options:
  - text: '`git merge origin/main` into the feature branch, which rewrites your 4 commits onto the new tip'
    correct: false
  - text: '`git push --force` the feature branch onto `main` so the history lines up'
    correct: false
  - text: '`git reset --hard origin/main`, which keeps your commits and brings in the new ones'
    correct: false
  - text: '`git fetch && git rebase origin/main` on the feature branch, resolve conflicts once per replayed commit, then open the PR'
    correct: true
  explanation: Rebase replays your commits on top of the new tip, giving a linear history. It rewrites commit hashes, which is safe only because the branch is private and unpushed. Merge keeps hashes but adds a merge commit. `reset --hard` would discard your commits.
- id_key: d85-cherry-pick
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 85 — Git.** A one-line hotfix commit `a1b2c3d` sits on `develop`, and you need exactly that fix on the `release/1.4` branch without pulling in the rest of `develop`. Which command sequence does that?'
  multiple: false
  options:
  - text: '`git switch release/1.4 && git merge develop`'
    correct: false
  - text: '`git switch release/1.4 && git cherry-pick a1b2c3d`'
    correct: true
  - text: '`git switch develop && git rebase release/1.4`'
    correct: false
  - text: '`git switch release/1.4 && git revert a1b2c3d`'
    correct: false
  explanation: '`cherry-pick` copies one commit''s change onto the current branch as a new commit. Merging `develop` brings every commit, rebasing `develop` moves the wrong branch, and `revert` undoes a change instead of applying it.'
- id_key: d85-bisect
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 85 — Git.** A regression appeared somewhere in 64 commits between a known-good tag `v1.0` and `HEAD`. Roughly how many builds/tests does `git bisect` need, and what do you run first?'
  multiple: false
  options:
  - text: At most 6 probes; run `git bisect start`, `git bisect bad HEAD`, `git bisect good v1.0`, then mark each checkout good or bad
    correct: true
  - text: At most 64 probes, because bisect checks every commit once; run `git bisect start v1.0`
    correct: false
  - text: At most 32 probes, because bisect only tests the newer half; run `git bisect run`
    correct: false
  - text: Exactly 1 probe, because bisect reads the commit messages; run `git bisect log`
    correct: false
  explanation: 'Bisect binary-searches the range: ceil(log2(64)) = 6. You mark one end bad and one end good, then answer for each checked-out commit (or automate it with `git bisect run <script>`). Finish with `git bisect reset`.'
- id_key: d85-bisect-sim
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 85 — Simulate git bisect.** Line 1 of standard input holds the commit names oldest to newest, separated by single spaces. Line 2 holds the same number of `0`/`1` flags: `1` means the test fails (bad) for that commit. The flags are monotonic (all `0` first, then all `1`) and the newest commit is always bad. Do a binary search that never probes the newest commit (it is already known bad) and the 'before the first commit' position (known good). Print `<first bad commit> <number of probes>` where a probe is one lookup into the flag list.

    Use `mid = (good + bad) // 2` with `good = -1` and `bad = n - 1`, probing while `bad - good > 1`.
  languages:
  - python
  starter_code:
    python: |
      import sys

      names, flags = sys.stdin.read().split("\n")[:2]
      names = names.split()
      flags = [int(x) for x in flags.split()]

      # >>> YOUR CODE BELOW: write bisect(names, flags) returning (first_bad_name, probes)

      # <<< END OF YOUR CODE
      name, probes = bisect(names, flags)
      print(name, probes)
  test_cases:
  - stdin: |
      c1 c2 c3 c4 c5 c6 c7 c8
      0 0 0 0 0 1 1 1
    expected: c6 3
    hidden: false
    weight: 1
  - stdin: |
      only
      1
    expected: only 0
    hidden: false
    weight: 1
  - stdin: |
      a b c d e f g h i j k l m n o p
      0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1
    expected: p 4
    hidden: true
    weight: 1
  - stdin: |
      a b c d e f g h i j k l m n o p
      1 1 1 1 1 1 1 1 1 1 1 1 1 1 1 1
    expected: a 4
    hidden: true
    weight: 1
  - stdin: |
      a b c
      0 1 1
    expected: b 2
    hidden: true
    weight: 1
  explanation: Keep `good` and `bad` as the bracket around the first bad commit. Each probe halves the bracket, so 64 commits need at most 6 probes, which is exactly what `git bisect` costs you.
- id_key: d86-layer-cache
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 86 — Docker.** A Dockerfile for a Django app does `COPY . .` and then `RUN pip install -r requirements.txt`. Every code edit re-installs all dependencies. What is the fix?'
  multiple: false
  options:
  - text: Add `--no-cache` to every `docker build` so layers stay small
    correct: false
  - text: '`COPY requirements.txt .` and `RUN pip install -r requirements.txt` first, then `COPY . .`, so the install layer is cached until requirements change'
    correct: true
  - text: Move `RUN pip install` into `CMD` so it runs at container start instead of build time
    correct: false
  - text: Use `ADD . .` instead of `COPY . .`, because ADD is cached more aggressively
    correct: false
  explanation: Docker invalidates a layer and every layer after it when its inputs change. Put rarely changing inputs (dependency manifests) early and frequently changing source late.
- id_key: d86-multistage
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 86 — Docker.** Why use a multi-stage build for a Node or Go service?'
  multiple: false
  options:
  - text: It runs the build stages in parallel containers, which makes the final container faster at runtime
    correct: false
  - text: It lets one container serve several ports without a compose file
    correct: false
  - text: Compile and install build tools in a builder stage, then `COPY --from=builder` only the artifact into a small runtime image
    correct: true
  - text: It encrypts the intermediate layers so secrets in them are safe
    correct: false
  explanation: The final image contains only what the last stage copies in, so compilers, caches and dev dependencies stay out. Intermediate layers are not encrypted, so secrets must still never be baked in.
- id_key: d86-depends-on-healthy
  type: mcq
  difficulty: advanced
  points: 1
  prompt: '**Day 86 — Docker Compose.** Your `web` service crashes on startup because Postgres accepts connections only a few seconds after its container starts. `depends_on: [db]` did not help. What does fix it?'
  multiple: false
  options:
  - text: Switch to `depends_on` with the list form, which waits for the port to open
    correct: false
  - text: 'Give `db` a `healthcheck` (for example `pg_isready`) and use `depends_on: { db: { condition: service_healthy } }`'
    correct: true
  - text: 'Add `restart: always` to `db` so it starts faster'
    correct: false
  - text: 'Set `network_mode: host` on `web` so it reaches the database sooner'
    correct: false
  explanation: 'Plain `depends_on` only orders container start, not readiness. `condition: service_healthy` waits for the healthcheck to pass. The app should still retry connections because the database can restart later.'
- id_key: d86-compose-lint
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 86 — Compose linter.** Standard input is a JSON object with a `services` map (insertion order matters). Each service may have `image`, `build`, `ports` (strings like `"8080:80"`), `depends_on` (a list of names, or a map of name to `{condition}`) and `healthcheck`. Report these mistakes, one line each, then print the lines sorted alphabetically (plain string order), or print `OK` if none:

    1. No `image` and no `build`: `<svc>: needs image or build`
    2. An `image` with no tag or with tag `latest` (a registry host with a port such as `reg:5000/app` has no tag unless a `:` follows the last `/`): `<svc>: unpinned image`
    3. A dependency that is not a service: `<svc>: unknown dependency <dep>`
    4. A `condition` of `service_healthy` on a known service that has no `healthcheck`: `<svc>: <dep> has no healthcheck`
    5. A host port already claimed by an earlier service in order (a bare container port like `"80"` has no host port and is ignored): `<svc>: host port <port> already used by <first svc>`
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      cfg = json.loads(sys.stdin.read())

      # >>> YOUR CODE BELOW: write lint(cfg) returning a list of issue strings

      # <<< END OF YOUR CODE
      issues = lint(cfg)
      print("\n".join(issues) if issues else "OK")
  test_cases:
  - stdin: '{"services": {"web": {"build": ".", "ports": ["8000:8000"], "depends_on": {"db": {"condition": "service_healthy"}}}, "db": {"image": "postgres:16", "healthcheck": {"test": ["CMD", "pg_isready"]}}}}'
    expected: OK
    hidden: false
    weight: 1
  - stdin: '{"services": {"web": {"image": "app", "ports": ["8000:8000"], "depends_on": ["db", "cache"]}, "db": {"image": "postgres:latest"}}}'
    expected: |-
      db: unpinned image
      web: unknown dependency cache
      web: unpinned image
    hidden: false
    weight: 1
  - stdin: '{"services": {"a": {"image": "x:1", "ports": ["8080:80", "80"]}, "b": {"image": "reg:5000/y", "ports": ["8080:81"], "depends_on": {"a": {"condition": "service_healthy"}}}, "c": {"ports": ["9090:1"]}}}'
    expected: |-
      b: a has no healthcheck
      b: host port 8080 already used by a
      b: unpinned image
      c: needs image or build
    hidden: true
    weight: 1
  - stdin: '{"services": {}}'
    expected: OK
    hidden: true
    weight: 1
  explanation: Walk the services once in insertion order, collecting messages, and sort at the end. Detect the tag by looking only after the last `/` so a registry port is not mistaken for a tag.
- id_key: d87-sql-injection
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 87 — Fix SQL injection.** The harness holds the vulnerable query as a comment. Write `find_user_ids(conn, name)` that returns the ids of users whose name equals the input exactly, using sqlite3 parameter binding (never string formatting). The harness prints `{"ids": [...], "total_users": N}` as JSON. A malicious name such as `'' OR ''1''=''1` must match nobody, and a legitimate name containing a quote (`o''brien`) must still match.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO users (id, name) VALUES (1, 'alice'), (2, 'bob'), (3, 'o''brien');
      """)
      name = sys.stdin.read().rstrip("\n")

      # The vulnerable version built the query with an f-string:
      #   conn.execute(f"SELECT id FROM users WHERE name = '{name}'")
      # >>> YOUR CODE BELOW: implement find_user_ids(conn, name) with a bound parameter

      # <<< END OF YOUR CODE
      ids = find_user_ids(conn, name)
      total = conn.execute("SELECT COUNT(*) FROM users").fetchone()[0]
      print(json.dumps({"ids": ids, "total_users": total}))
  test_cases:
  - stdin: alice
    expected: '{"ids": [1], "total_users": 3}'
    hidden: false
    weight: 1
  - stdin: ''' OR ''1''=''1'
    expected: '{"ids": [], "total_users": 3}'
    hidden: false
    weight: 1
  - stdin: o'brien
    expected: '{"ids": [3], "total_users": 3}'
    hidden: true
    weight: 1
  - stdin: x'; DROP TABLE users;--
    expected: '{"ids": [], "total_users": 3}'
    hidden: true
    weight: 1
  explanation: Placeholders send the value to SQLite separately from the SQL text, so quotes are data, not syntax. Escaping quotes by hand is fragile and breaks legitimate names; binding fixes both problems.
- id_key: d87-xss-escape
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 87 — Fix XSS by output escaping.** A comment renderer interpolates user text straight into HTML. Write `escape_html(text)` replacing exactly these characters: `&` -> `&amp;`, `<` -> `&lt;`, `>` -> `&gt;`, `"` -> `&quot;`, `''` -> `&#x27;` (each character replaced once, so `&` must not be double-escaped), and `render_comment(text)` returning `<p>` + escaped text + `</p>`. The harness feeds every input line through `render_comment` and prints one result per line.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = sys.stdin.read().split("\n")
      if lines and lines[-1] == "":
          lines.pop()

      # >>> YOUR CODE BELOW: write escape_html(text) and render_comment(text)

      # <<< END OF YOUR CODE
      for line in lines:
          print(render_comment(line))
  test_cases:
  - stdin: |
      hello world
    expected: <p>hello world</p>
    hidden: false
    weight: 1
  - stdin: |
      <script>alert(1)</script>
    expected: <p>&lt;script&gt;alert(1)&lt;/script&gt;</p>
    hidden: false
    weight: 1
  - stdin: |
      <img src=x onerror="alert('x')">
      Tom & Jerry &amp; co
    expected: |-
      <p>&lt;img src=x onerror=&quot;alert(&#x27;x&#x27;)&quot;&gt;</p>
      <p>Tom &amp; Jerry &amp;amp; co</p>
    hidden: true
    weight: 1
  - stdin: |
      a < b && b > c
    expected: <p>a &lt; b &amp;&amp; b &gt; c</p>
    hidden: true
    weight: 1
  explanation: Escape on output, in the context where the data lands (HTML body here). A single pass character map avoids the classic mistake of escaping `&` after the other replacements. Frameworks like React and Django templates do this by default; bypasses such as `dangerouslySetInnerHTML` and `|safe` are where XSS returns.
- id_key: d87-config-audit
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 87 — Leaked secrets and CORS audit.** Standard input is a JSON config with `secret_source` (`"env"` or `"literal"`), `cors_origins` (list of strings), `allow_credentials` (bool) and `debug` (bool). Write `audit(cfg)` returning a sorted list of issue codes: `hardcoded-secret` when the secret is `literal`; `cors-wildcard` when `"*"` is among the origins; `cors-credentials-wildcard` additionally when a wildcard origin is combined with `allow_credentials` true; `debug-enabled` when `debug` is true. The harness prints the list with `json.dumps` (an empty list prints `[]`).'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      cfg = json.loads(sys.stdin.read())

      # >>> YOUR CODE BELOW: write audit(cfg) returning a sorted list of issue codes

      # <<< END OF YOUR CODE
      print(json.dumps(audit(cfg)))
  test_cases:
  - stdin: '{"secret_source":"env","cors_origins":["https://app.example.com"],"allow_credentials":true,"debug":false}'
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: '{"secret_source":"literal","cors_origins":["*"],"allow_credentials":true,"debug":true}'
    expected: '["cors-credentials-wildcard", "cors-wildcard", "debug-enabled", "hardcoded-secret"]'
    hidden: false
    weight: 1
  - stdin: '{"secret_source":"env","cors_origins":["*"],"allow_credentials":false,"debug":false}'
    expected: '["cors-wildcard"]'
    hidden: true
    weight: 1
  - stdin: '{"secret_source":"literal","cors_origins":[],"allow_credentials":false,"debug":true}'
    expected: '["debug-enabled", "hardcoded-secret"]'
    hidden: true
    weight: 1
  explanation: Browsers refuse a wildcard origin together with credentials, and the usual workaround of echoing back any Origin is worse. Secrets belong in the environment or a secret manager, and a committed secret must be rotated, not just deleted.
- id_key: d87-csrf
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 87 — Security.** Your API authenticates with a session cookie. Which defence stops a malicious site from making a logged-in user''s browser submit a state-changing POST?'
  multiple: false
  options:
  - text: Hash the password with a stronger algorithm such as bcrypt
    correct: false
  - text: Serve the site over HTTPS only
    correct: false
  - text: A per-session CSRF token checked on every unsafe request, plus `SameSite=Lax` or `Strict` on the session cookie
    correct: true
  - text: Validate the `Content-Length` header on every request
    correct: false
  explanation: CSRF abuses the browser attaching cookies automatically. A secret token the attacker cannot read, and SameSite cookies, break that. Password hashing and HTTPS protect other threats.
- id_key: d87-cors
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 87 — Security.** What does CORS actually control?'
  multiple: false
  options:
  - text: Which origins a browser lets read a cross-origin response, enforced by the browser from the server's `Access-Control-*` headers
    correct: true
  - text: Which clients the server accepts, so it blocks `curl` and scripts
    correct: false
  - text: Which cookies the server may set on its own domain
    correct: false
  - text: Whether the request is encrypted in transit
    correct: false
  explanation: CORS is a browser rule for reading cross-origin responses. It does not stop non-browser clients, so it is not authentication. Always authorize on the server.
- id_key: d87-cookie-flags
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 87 — Security.** Which cookie attribute set best protects a session cookie from script theft, plain-HTTP leakage and cross-site sends?'
  multiple: false
  options:
  - text: '`Path=/; Max-Age=31536000`'
    correct: false
  - text: '`Domain=.example.com; Expires=never`'
    correct: false
  - text: '`Secure` alone is enough'
    correct: false
  - text: '`HttpOnly; Secure; SameSite=Lax`'
    correct: true
  explanation: '`HttpOnly` hides it from JavaScript, `Secure` restricts it to HTTPS and `SameSite` limits cross-site sending.'
- id_key: d88-expense-core
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 88 — Expense tracker core.** Build the logic behind the capstone API. All money is an integer number of paise (`*_cents` in this stack are paise); never use floats. Implement `Tracker.execute(line)` for these commands, one per input line, printing one result line per command:

    - `ADD <id> <YYYY-MM-DD> <category> <paise>`: `OK`, or `ERR amount` when paise <= 0, or `ERR duplicate` when the id exists (check amount first).
    - `DELETE <id>`: `OK` or `ERR missing`.
    - `FILTER <category|-> <from|-> <to|->`: a JSON list (`json.dumps`) of matching ids ordered by date then id; `-` means no filter; the date bounds are inclusive and compared as strings.
    - `SUMMARY <YYYY-MM>`: `json.dumps` of `{"total": <paise>, "display": "<rupees>.<2-digit paise>", "by_category": {...}}` with keys sorted. `display` is built with integer division, e.g. 123450 -> `1234.50`.
    - Anything else: `ERR command`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      lines = [l for l in sys.stdin.read().split("\n") if l.strip()]

      # >>> YOUR CODE BELOW: write class Tracker with execute(line) returning the output line

      # <<< END OF YOUR CODE
      t = Tracker()
      for line in lines:
          print(t.execute(line))
  test_cases:
  - stdin: |
      ADD e1 2025-01-05 food 25000
      ADD e2 2025-01-20 travel 120050
      ADD e3 2025-02-01 food 9900
      FILTER food - -
      SUMMARY 2025-01
      SUMMARY 2025-03
    expected: |-
      OK
      OK
      OK
      ["e1", "e3"]
      {"total": 145050, "display": "1450.50", "by_category": {"food": 25000, "travel": 120050}}
      {"total": 0, "display": "0.00", "by_category": {}}
    hidden: false
    weight: 1
  - stdin: |
      ADD a 2025-03-10 rent 1500000
      ADD a 2025-03-11 rent 5
      ADD b 2025-03-11 misc 0
      DELETE a
      DELETE a
      SUMMARY 2025-03
      PING
    expected: |-
      OK
      ERR duplicate
      ERR amount
      OK
      ERR missing
      {"total": 0, "display": "0.00", "by_category": {}}
      ERR command
    hidden: false
    weight: 1
  - stdin: |
      ADD x2 2025-05-02 food 100
      ADD x1 2025-05-02 food 250
      ADD x3 2025-04-30 fun 7
      FILTER - 2025-05-01 2025-05-31
      FILTER fun - 2025-04-30
      SUMMARY 2025-05
    expected: |-
      OK
      OK
      OK
      ["x1", "x2"]
      ["x3"]
      {"total": 350, "display": "3.50", "by_category": {"food": 350}}
    hidden: true
    weight: 1
  explanation: Keep money in integer paise end to end and format only at the edge. Sorting `(date, id)` tuples gives the stable ordering required, and a dict keyed by id enforces uniqueness the way a database unique constraint would.
- id_key: d89-chart-series
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 89 — Chart data.** Standard input is a JSON object `{"expenses": [{"id", "date": "YYYY-MM-DD", "category", "paise"}]}`. Write `buildSeries(expenses)` returning `{labels, series}`: `labels` is every month `YYYY-MM` from the earliest to the latest expense month, with no gaps; `series` has one entry `{category, data}` per category sorted alphabetically, where `data[i]` is the total paise for that category in `labels[i]` (0 when none). With no expenses return `{labels: [], series: []}`. The harness prints `JSON.stringify` of the result (no spaces).'
  languages:
  - javascript
  starter_code:
    javascript: |
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));

      // >>> YOUR CODE BELOW: write buildSeries(expenses)

      // <<< END OF YOUR CODE
      console.log(JSON.stringify(buildSeries(input.expenses)));
  test_cases:
  - stdin: '{"expenses":[{"id":"a","date":"2025-01-10","category":"food","paise":500},{"id":"b","date":"2025-03-02","category":"food","paise":300},{"id":"c","date":"2025-01-30","category":"fun","paise":1000}]}'
    expected: '{"labels":["2025-01","2025-02","2025-03"],"series":[{"category":"food","data":[500,0,300]},{"category":"fun","data":[1000,0,0]}]}'
    hidden: false
    weight: 1
  - stdin: '{"expenses":[]}'
    expected: '{"labels":[],"series":[]}'
    hidden: false
    weight: 1
  - stdin: '{"expenses":[{"id":"a","date":"2024-11-30","category":"rent","paise":100},{"id":"b","date":"2025-02-01","category":"rent","paise":200},{"id":"c","date":"2024-12-15","category":"rent","paise":50}]}'
    expected: '{"labels":["2024-11","2024-12","2025-01","2025-02"],"series":[{"category":"rent","data":[100,50,0,200]}]}'
    hidden: true
    weight: 1
  explanation: Generate the month axis explicitly so a month with no spending still appears as 0 instead of silently shortening the chart. Roll the year over when the month passes 12.
- id_key: d89-filter-reducer
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 89 — Filter state reducer.** Write a pure `reducer(state, action)` for the expense filter bar. The state is `{category, from, to, search}` (initially `null, null, null, ''''`). Actions: `{type:''setCategory'', value}`, `{type:''setRange'', from, to}`, `{type:''setSearch'', value}` (store it trimmed and lower-cased) and `{type:''clear''}` (back to the initial state). Never mutate; keep the key order `category, from, to, search`. React only re-renders when the reference changes, so return the **same object** when an action changes nothing (and for unknown action types). The harness applies the `actions` array from the input and prints `JSON.stringify({state, renders})`, where `renders` counts how many actions returned a new object.'
  languages:
  - javascript
  starter_code:
    javascript: |
      const input = JSON.parse(require('fs').readFileSync(0, 'utf8'));

      const initialState = { category: null, from: null, to: null, search: '' };

      // >>> YOUR CODE BELOW: write reducer(state, action)

      // <<< END OF YOUR CODE
      let state = initialState;
      let renders = 0;
      for (const action of input.actions) {
        const next = reducer(state, action);
        if (next !== state) renders += 1;
        state = next;
      }
      console.log(JSON.stringify({ state, renders }));
  test_cases:
  - stdin: '{"actions":[{"type":"setCategory","value":"food"},{"type":"setSearch","value":"  Lunch "},{"type":"setRange","from":"2025-01-01","to":"2025-01-31"}]}'
    expected: '{"state":{"category":"food","from":"2025-01-01","to":"2025-01-31","search":"lunch"},"renders":3}'
    hidden: false
    weight: 1
  - stdin: '{"actions":[{"type":"setCategory","value":"food"},{"type":"setCategory","value":"food"},{"type":"noop"},{"type":"clear"},{"type":"clear"}]}'
    expected: '{"state":{"category":null,"from":null,"to":null,"search":""},"renders":2}'
    hidden: false
    weight: 1
  - stdin: '{"actions":[{"type":"setSearch","value":"   "},{"type":"setRange","from":null,"to":null},{"type":"setSearch","value":"Tea"},{"type":"setSearch","value":"tea "}]}'
    expected: '{"state":{"category":null,"from":null,"to":null,"search":"tea"},"renders":1}'
    hidden: true
    weight: 1
  explanation: A reducer that returns the old reference on a no-op avoids useless renders and makes `useReducer` bail out. Normalise values (trim, lower-case) before comparing so equivalent input is detected as unchanged.
- id_key: d90-readme-check
  type: coding
  difficulty: beginner
  points: 2
  prompt: '**Day 90 — README gate.** A release needs a README with these sections as Markdown headings (any level, case-insensitive, whole heading text): `Overview`, `Setup`, `Usage`, `Testing`, `Docker`, `API`. Read the README from standard input and write `missing_sections(text)` returning the missing section names in the order listed above. Lines inside fenced code blocks are not special here. The harness prints the list with `json.dumps`.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      text = sys.stdin.read()
      REQUIRED = ["Overview", "Setup", "Usage", "Testing", "Docker", "API"]

      # >>> YOUR CODE BELOW: write missing_sections(text)

      # <<< END OF YOUR CODE
      print(json.dumps(missing_sections(text)))
  test_cases:
  - stdin: |
      # Tracker
      ## Overview
      text
      ## Setup
      ## Usage
    expected: '["Testing", "Docker", "API"]'
    hidden: false
    weight: 1
  - stdin: |
      # Overview
      ## setup
      ### USAGE
      ## Testing
      ## Docker
      ## API
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: ''
    expected: '["Overview", "Setup", "Usage", "Testing", "Docker", "API"]'
    hidden: true
    weight: 1
  - stdin: |
      ## API reference
      ## Overview of things
    expected: '["Overview", "Setup", "Usage", "Testing", "Docker", "API"]'
    hidden: true
    weight: 1
  explanation: A tiny automated gate catches the boring omissions before a reviewer does. Match the whole heading text so `API reference` does not count as `API`.
- id_key: d90-release-ready
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 90 — Ship it.** Which set best defines ''ready to release'' for the capstone?'
  multiple: false
  options:
  - text: Tests pass in a clean checkout, the Docker image builds and runs with only documented env vars, no secrets are committed, and the README lets a stranger run it in under 10 minutes
    correct: true
  - text: The code compiles on your laptop and the main screen looks right
    correct: false
  - text: Every file has a comment and the repository has at least 100 commits
    correct: false
  - text: The app works when the author runs it with the database already seeded by hand
    correct: false
  explanation: 'Release readiness means reproducible from a clean state: automated tests, a runnable image, no leaked secrets and documentation someone else can follow.'
- id_key: d90-semver-tag
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 90 — Ship it.** You fixed a bug without changing any public behaviour. Under semantic versioning, which tag moves from `v1.2.3`?'
  multiple: false
  options:
  - text: '`v1.3.0`'
    correct: false
  - text: '`v1.2.4`'
    correct: true
  - text: '`v2.0.0`'
    correct: false
  - text: '`v1.2.3-final`'
    correct: false
  explanation: Patch versions are for backwards-compatible fixes, minor for backwards-compatible features and major for breaking changes. Tag with `git tag -a v1.2.4 -m "..."` and push the tag.
- id_key: d91-secret-history
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 91 — Revision.** A teammate commits `.env` with a real database password, then removes it in the next commit. What is the correct response?'
  multiple: false
  options:
  - text: Nothing, the file is deleted in HEAD so the secret is gone
    correct: false
  - text: Force-push once and keep using the same password
    correct: false
  - text: Rotate the password because it remains in git history, add `.env` to `.gitignore`, and load config from environment variables
    correct: true
  - text: Rename the file to `.env.bak` and commit it
    correct: false
  explanation: Git history keeps every committed secret, so only rotation makes it safe. Rewriting history helps too but never replaces rotating.
- id_key: d91-money-int
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 91 — Revision.** Why does the capstone store expense amounts as integer paise instead of floats?'
  multiple: false
  options:
  - text: Integers use less memory than floats in every language
    correct: false
  - text: SQL does not allow decimal columns
    correct: false
  - text: Binary floats cannot represent most decimal fractions exactly, so sums drift (0.1 + 0.2 != 0.3); integers add exactly
    correct: true
  - text: JSON cannot carry floating point numbers
    correct: false
  explanation: Store the smallest currency unit as an integer, do the arithmetic there and format at the edge.
- id_key: d91-reducer-ref
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 91 — Revision.** In a React `useReducer`, what happens when the reducer returns the same state reference?'
  multiple: false
  options:
  - text: React bails out of re-rendering that component for that update
    correct: true
  - text: React re-renders but skips effects
    correct: false
  - text: React throws an error about unchanged state
    correct: false
  - text: React deep-compares and logs a warning
    correct: false
  explanation: State comparison uses `Object.is`, so returning the same reference is the signal for 'nothing changed'.
---

# Days 85-91: Tooling and capstone

Use the editor as a fast feedback loop: write from scratch, press **Run** for the visible cases, then **Submit** to include the hidden ones. Parts that need a terminal are checked by the definition-of-done lists below, which you tick off yourself.

## Day 85 — Git

- Multiple choice on rebase versus merge, `cherry-pick` and `bisect`.
- Coding: simulate `git bisect` with binary search (checked by hidden test cases).

Definition of done (run in a scratch repo, `mkdir gitlab && cd gitlab && git init -b main`):

1. Create five commits where the third introduces a bug: a file `app.txt` that gains the line `BUG` in commit 3 (`echo BUG >> app.txt`). Verify `git log --oneline` shows five commits.
2. `git bisect start`, `git bisect bad HEAD`, `git bisect good HEAD~4`, then `git bisect run sh -c '! grep -q BUG app.txt'`. Verify the output names your commit 3 as the first bad commit, then `git bisect reset`.
3. `git switch -c feature HEAD~2`, add two commits, advance `main` by one commit, then `git rebase main` on `feature`. Verify `git log --oneline --graph --all` is a straight line with no merge commit.
4. `git switch main && git cherry-pick <hash of one feature commit>`. Verify `git log -1` shows that change as a new commit with a different hash.
5. Create a conflict (edit the same line on two branches), run `git merge`, fix it, `git add`, and finish with `git commit`. Verify `git status` is clean.

## Day 86 — Docker

- Multiple choice on layer caching, multi-stage builds and `service_healthy`.
- Coding: a compose configuration linter.

Definition of done (Dockerfile and compose for the Day 88 backend, or any small web app with Postgres and Redis):

1. `Dockerfile` copies the dependency manifest first, installs, then copies the source, so editing code does not reinstall packages. Verify by rebuilding after a code-only change: the install step shows `CACHED`.
2. Multi-stage or slim base image, a non-root `USER`, a pinned base tag (no `latest`) and a `.dockerignore` excluding `.git`, `.env` and caches.
3. `docker-compose.yml` defines `web`, `db` (Postgres, named volume) and `redis`; `db` has a `pg_isready` healthcheck; `web` uses `depends_on` with `condition: service_healthy`; all secrets come from an `.env` that is git-ignored, with an `.env.example` committed.
4. `docker compose up --build -d`, then `docker compose ps` shows every service `healthy` or `running`. `curl -i localhost:<port>/health` returns 200.
5. `docker compose down` followed by `docker compose up -d` keeps the database rows (the volume persisted); `docker compose down -v` wipes them.

## Day 87 — Security basics

- Coding: fix SQL injection with bound parameters, fix XSS with output escaping, audit a config for hardcoded secrets and CORS mistakes.
- Multiple choice on CSRF, CORS and cookie flags.

Definition of done: add one test per fix in your capstone (a malicious input that must fail safely), and confirm nothing sensitive was committed with `git log -p | grep -i -E "password|secret|token"` (review every hit).

## Day 88 — Capstone backend

- Coding: the expense tracker core in integer paise (add, delete, filter, monthly summary), checked by hidden cases.

API acceptance checklist (build it over this core with the framework you like):

1. `POST /expenses` with `{"date","category","paise"}` returns 201 and the stored row; non-positive `paise` or a bad date returns 400 with an error body.
2. `GET /expenses?category=&from=&to=&page=` returns a paginated list (an empty list is `[]`, never `null`).
3. `DELETE /expenses/{id}` returns 204, then 404 on a repeat.
4. `GET /summary?month=YYYY-MM` returns totals per category that equal the sum of the listed rows.
5. Requests are scoped to the signed-in user: user B cannot read or delete user A's row (verify with two tokens, expect 404).
6. Your test runner covers the amount rule, the month boundary (`2025-01-31` versus `2025-02-01`) and the ownership check.

## Day 89 — Capstone frontend

- Coding (JavaScript): build chart series data from expenses, and a filter reducer.

React UI acceptance checklist:

1. Expense list renders from the API with loading, empty and error states.
2. Add-expense form validates amount (> 0) and date, and shows rupees while sending paise.
3. Filter bar (category, date range, search) is driven by the reducer, and the URL query string mirrors it.
4. A chart renders the series from `buildSeries`, with axis labels and an accessible text alternative.
5. Keyboard: every control is reachable with Tab and the form submits with Enter. Check at 375 px and 1280 px widths without horizontal scroll.

## Day 90 — Ship it

- Multiple choice on release readiness and semantic versioning.
- Coding: a README section gate.

Definition of done:

1. From a fresh clone (`git clone <repo> fresh && cd fresh`), follow only your README and reach a running app. Time it: under 10 minutes.
2. Tests: one command (for example `make test`) runs backend and frontend tests and exits 0.
3. Docker: `docker compose up --build` works from the fresh clone with only variables listed in `.env.example`.
4. README contains Overview, Setup, Usage, Testing, Docker and API sections, plus a screenshot or short GIF.
5. `git tag -a v0.1.0 -m "first release"` and `git push --tags`; write release notes listing features and known limits.

## Day 91 — Revision

- Three mixed multiple-choice questions across Days 85-90.
- Redo Day 85 (git bisect and rebase in a scratch repo) from a blank terminal and record your confidence.
