---
kind: quiz
id_key: interview-prep-45/code-comeback/db-design
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — DB Design and LLD
position: 11
estimated_minutes: 240
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 240
questions:
- id_key: d64-book-seat
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 64 — Fix the double-booking race.** Implement `book(conn, seat_id, user)` so a seat can never be sold twice. It returns True when `user` got the seat and False when somebody already holds it. The harness runs several threads against one SQLite file, each with its own connection (autocommit mode, so you control transactions with explicit `BEGIN IMMEDIATE` / `COMMIT` / `ROLLBACK`). Every SELECT sleeps 50 ms to simulate network latency, which makes the classic check-then-update race fire reliably. Standard input is `SEAT_ID CONTENDERS`. The output reports how many threads were told they won and whether the stored owner is one of the winners; exactly one winner is required.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys
      import tempfile
      import threading
      import time
      from pathlib import Path


      class SlowConnection(sqlite3.Connection):
          """Every SELECT pays 50 ms of simulated latency, widening the race window."""

          def execute(self, sql, *args):
              cur = super().execute(sql, *args)
              if sql.lstrip().upper().startswith("SELECT"):
                  time.sleep(0.05)
              return cur


      def book(conn, seat_id, user):
          """Return True if `user` got the seat, False if it was already taken."""


      # === harness (do not edit) ===
      seat_id, contenders = (int(x) for x in sys.stdin.read().split())
      with tempfile.TemporaryDirectory() as tmp:
          path = str(Path(tmp) / "seats.db")
          setup = sqlite3.connect(path, isolation_level=None)
          setup.execute("CREATE TABLE seats (id INTEGER PRIMARY KEY, booked_by TEXT)")
          setup.executemany("INSERT INTO seats (id) VALUES (?)", [(i,) for i in range(1, 6)])
          setup.close()

          results = {}
          barrier = threading.Barrier(contenders)

          def worker(user):
              conn = sqlite3.connect(path, timeout=30, isolation_level=None, factory=SlowConnection, check_same_thread=False)
              try:
                  barrier.wait()
                  results[user] = book(conn, seat_id, user)
              finally:
                  conn.close()

          threads = [threading.Thread(target=worker, args=(f"user{i}",)) for i in range(contenders)]
          for t in threads:
              t.start()
          for t in threads:
              t.join()

          check = sqlite3.connect(path)
          owner = check.execute("SELECT booked_by FROM seats WHERE id = ?", (seat_id,)).fetchone()[0]
          others = check.execute("SELECT COUNT(*) FROM seats WHERE booked_by IS NOT NULL AND id != ?", (seat_id,)).fetchone()[0]
          check.close()
          winners = [u for u, ok in results.items() if ok]
          print(json.dumps({"told_booked": len(winners), "owner_is_winner": owner in winners, "other_seats_touched": others}))
  test_cases:
  - stdin: 1 2
    expected: '{"told_booked": 1, "owner_is_winner": true, "other_seats_touched": 0}'
    hidden: false
    weight: 1
  - stdin: 3 6
    expected: '{"told_booked": 1, "owner_is_winner": true, "other_seats_touched": 0}'
    hidden: true
    weight: 1
  - stdin: 5 10
    expected: '{"told_booked": 1, "owner_is_winner": true, "other_seats_touched": 0}'
    hidden: true
    weight: 1
  explanation: 'The bug is check-then-act: two sessions both see the seat as free before either writes. `BEGIN IMMEDIATE` takes SQLite''s write lock up front so the check and the update are one critical section; the other threads wait (busy timeout) and then see the seat as taken. A conditional `UPDATE ... WHERE booked_by IS NULL` plus a rowcount check is the single-statement alternative. In PostgreSQL/Django the equivalent is `transaction.atomic()` with `select_for_update()` on the seat row, or a unique constraint on (show_id, seat_id).'
- id_key: d64-mcq-anomaly
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 64 — Isolation levels.** Inside one transaction you read a row twice; between the reads another transaction updates that row and commits. The second read returns a different value. Which anomaly is this, and which standard isolation level is the first to forbid it?'
  multiple: false
  options:
  - text: Dirty read; READ COMMITTED
    correct: false
  - text: Phantom read; SERIALIZABLE only
    correct: false
  - text: Non-repeatable read; REPEATABLE READ
    correct: true
  - text: Lost update; READ UNCOMMITTED
    correct: false
  explanation: A dirty read sees uncommitted data (forbidden from READ COMMITTED up). A non-repeatable read sees a different committed value for a row already read (forbidden from REPEATABLE READ up). A phantom read is about new or vanished rows matching a predicate.
- id_key: d64-mcq-select-for-update
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 64 — select_for_update.** In Django, `with transaction.atomic(): seat = Seat.objects.select_for_update().get(pk=pk)` is used before booking a seat. What does it actually guarantee?'
  multiple: false
  options:
  - text: No other transaction can read the row until commit
    correct: false
  - text: Other transactions that try to lock or modify that row wait until this transaction commits or rolls back, so check-then-update is serialised
    correct: true
  - text: It locks the whole table
    correct: false
  - text: It works outside a transaction and holds the lock until the Python object is garbage collected
    correct: false
  explanation: '`SELECT ... FOR UPDATE` takes a row-level write lock that lasts until the end of the surrounding transaction (hence it must run inside `atomic()`). Plain reads are not blocked under MVCC. Use `nowait=True` or `skip_locked=True` to avoid waiting.'
- id_key: d64-mcq-deadlock
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 64 — Deadlocks.** Transfer A->B and transfer B->A run concurrently; each locks its source account row first, then the destination, and the database aborts one of them with a deadlock error. What is the standard prevention?'
  multiple: false
  options:
  - text: Always lock rows in a consistent global order, for example ascending account id, regardless of transfer direction
    correct: true
  - text: Lower the isolation level to READ UNCOMMITTED
    correct: false
  - text: Retry forever without any lock ordering
    correct: false
  - text: Remove the transaction so nothing is locked
    correct: false
  explanation: A deadlock needs a cycle of waits. A consistent lock order makes cycles impossible. Retrying on deadlock is still sensible as a safety net, but it is not a prevention.
- id_key: d65-mcq-tenancy-model
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 65 — Shared vs schema-per-tenant.** A SaaS expects 20,000 small tenants, each with a few MB of data, and ships schema migrations weekly. Which model fits best?'
  multiple: false
  options:
  - text: A separate database server per tenant
    correct: false
  - text: A separate PostgreSQL schema per tenant, migrated one by one
    correct: false
  - text: One shared schema with a tenant_id column on every table (optionally enforced with row-level security)
    correct: true
  - text: One table per tenant created at sign-up
    correct: false
  explanation: Shared tables scale to many small tenants and need one migration. Schema-per-tenant gives stronger isolation and easy per-tenant restore but makes migrations, connection pooling and catalog size painful at tens of thousands of tenants. Database-per-tenant fits a few large or regulated tenants.
- id_key: d65-mcq-composite-fk
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 65 — Tenant-safe foreign keys.** `tasks.project_id REFERENCES projects(id)` exists, and every row has a tenant_id. A bug writes a task for tenant 1 that points at a project owned by tenant 2, and the database accepts it. What is the structural fix?'
  multiple: false
  options:
  - text: Add an application-level if statement in every service method
    correct: false
  - text: Remove tenant_id from tasks and join through projects
    correct: false
  - text: Index tasks.tenant_id
    correct: false
  - text: Make (tenant_id, id) unique on projects and reference it with a composite foreign key (tenant_id, project_id) from tasks
    correct: true
  explanation: A composite foreign key lets the database itself reject cross-tenant references, so a missed WHERE clause cannot corrupt data. Application checks and indexes do not enforce anything.
- id_key: d65-mcq-tenant-index
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 65 — Tenant-scoped indexes.** Nearly every query is `WHERE tenant_id = ? AND status = ? ORDER BY created_at DESC`. Which index is the best default?'
  multiple: false
  options:
  - text: (created_at, status, tenant_id)
    correct: false
  - text: (tenant_id, status, created_at)
    correct: true
  - text: (status) alone
    correct: false
  - text: (tenant_id) and a separate (created_at) index
    correct: false
  explanation: Equality columns come first (tenant_id, status) followed by the sort column so one index seek returns rows already in order. Putting tenant_id first also keeps each tenant's data physically close together.
- id_key: d65-tenant-ddl
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 65 — Tenant-safe DDL.** Write the DDL (assign to `DDL`) for a multi-tenant schema: `tenants(id, name)`, `projects(id, tenant_id, name)` and `tasks(id, tenant_id, project_id, title)`. Required behaviour: every project and task belongs to an existing tenant; a task may only point at a project of the SAME tenant (use a composite foreign key); a project name is unique within a tenant but may repeat across tenants; no NULL tenant. The harness enables foreign keys, inserts seed data, then tries the scenario named on standard input and prints `ok` or `rejected`.'
  languages:
  - python
  starter_code:
    python: |
      import sqlite3
      import sys

      DDL = """
      -- write CREATE TABLE statements for tenants, projects and tasks
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:", isolation_level=None)
      db.execute("PRAGMA foreign_keys = ON")
      db.executescript(DDL)
      db.execute("INSERT INTO tenants (id, name) VALUES (1, 'acme'), (2, 'globex')")
      db.execute("INSERT INTO projects (id, tenant_id, name) VALUES (10, 1, 'Alpha'), (20, 2, 'Beta')")


      def attempt(sql):
          try:
              db.execute(sql)
              return "ok"
          except sqlite3.IntegrityError:
              return "rejected"


      SCENARIOS = {
          "task_same_tenant": "INSERT INTO tasks (id, tenant_id, project_id, title) VALUES (100, 1, 10, 't')",
          "task_cross_tenant": "INSERT INTO tasks (id, tenant_id, project_id, title) VALUES (101, 1, 20, 't')",
          "project_duplicate_name_same_tenant": "INSERT INTO projects (id, tenant_id, name) VALUES (11, 1, 'Alpha')",
          "project_same_name_other_tenant": "INSERT INTO projects (id, tenant_id, name) VALUES (21, 2, 'Alpha')",
          "project_unknown_tenant": "INSERT INTO projects (id, tenant_id, name) VALUES (30, 99, 'Ghost')",
          "project_null_tenant": "INSERT INTO projects (id, tenant_id, name) VALUES (31, NULL, 'Orphan')",
      }
      name = sys.stdin.read().strip()
      print(name, attempt(SCENARIOS[name]))
  test_cases:
  - stdin: task_same_tenant
    expected: task_same_tenant ok
    hidden: false
    weight: 1
  - stdin: task_cross_tenant
    expected: task_cross_tenant rejected
    hidden: false
    weight: 1
  - stdin: project_duplicate_name_same_tenant
    expected: project_duplicate_name_same_tenant rejected
    hidden: true
    weight: 1
  - stdin: project_same_name_other_tenant
    expected: project_same_name_other_tenant ok
    hidden: true
    weight: 1
  - stdin: project_unknown_tenant
    expected: project_unknown_tenant rejected
    hidden: true
    weight: 1
  - stdin: project_null_tenant
    expected: project_null_tenant rejected
    hidden: true
    weight: 1
  explanation: The parent key of a composite foreign key must be unique, hence `UNIQUE (tenant_id, id)` on projects even though id is already the primary key. The child repeats tenant_id, so the database refuses a task whose tenant differs from its project's tenant. In PostgreSQL combine this with row-level security policies keyed on a `current_setting('app.tenant_id')` value.
- id_key: d66-mcq-srp
  type: mcq
  difficulty: beginner
  points: 1
  prompt: '**Day 66 — Spot the violation.** `class Invoice` has `calculate_total()`, `render_pdf()` and `save_to_database()`. Which principle does it break most clearly?'
  multiple: false
  options:
  - text: 'Single Responsibility: pricing, presentation and persistence change for different reasons'
    correct: true
  - text: Liskov Substitution
    correct: false
  - text: Interface Segregation
    correct: false
  - text: Open/Closed
    correct: false
  explanation: One class, three reasons to change (tax rules, PDF layout, storage). Split it into a calculator, a renderer and a repository.
- id_key: d66-mcq-ocp
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 66 — Spot the violation.** `def area(shape): if shape.kind == ''circle'': ... elif shape.kind == ''square'': ...` must be edited every time a new shape is added. Which principle is violated and what fixes it?'
  multiple: false
  options:
  - text: Dependency Inversion; inject a database
    correct: false
  - text: Open/Closed; give each shape an `area()` method (polymorphism) so new shapes are added without editing existing code
    correct: true
  - text: Single Responsibility; move the function to another file
    correct: false
  - text: Liskov; make Shape a concrete class
    correct: false
  explanation: Code should be open for extension and closed for modification. Replace the type switch with polymorphism or a registry.
- id_key: d66-mcq-lsp
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 66 — Spot the violation.** `class Penguin(Bird)` overrides `fly()` to raise `NotImplementedError`, and a function `launch(birds)` calls `fly()` on every bird. Which principle is broken?'
  multiple: false
  options:
  - text: Open/Closed
    correct: false
  - text: Single Responsibility
    correct: false
  - text: 'Liskov Substitution: a subtype cannot stand in for its base type without breaking callers'
    correct: true
  - text: Dependency Inversion
    correct: false
  explanation: Model flying as a separate capability (a `FlyingBird` base or a mixin) so only birds that can fly promise `fly()`.
- id_key: d66-mcq-isp
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 66 — Spot the violation.** The `Worker` interface requires `work()` and `eat()`. The `Robot` class implements `eat()` by raising an error. Which principle is violated?'
  multiple: false
  options:
  - text: Liskov Substitution only
    correct: false
  - text: Single Responsibility
    correct: false
  - text: Open/Closed
    correct: false
  - text: 'Interface Segregation: clients are forced to depend on methods they do not use'
    correct: true
  explanation: Split into `Workable` and `Eatable`; Robot implements only `Workable`.
- id_key: d66-mcq-dip
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 66 — Spot the violation.** `class ReportService:` does `self.db = PostgresDatabase()` inside `__init__`, so unit tests need a live Postgres. What is the principle and the fix?'
  multiple: false
  options:
  - text: Dependency Inversion; depend on an abstraction and pass an implementation into the constructor
    correct: true
  - text: Single Responsibility; delete the class
    correct: false
  - text: Open/Closed; subclass PostgresDatabase
    correct: false
  - text: Interface Segregation; add more methods to the class
    correct: false
  explanation: High-level policy should not construct low-level details. Inject a repository interface; tests pass an in-memory fake.
- id_key: d66-split-god-class
  type: coding
  difficulty: advanced
  points: 6
  prompt: '**Day 66 — Split the god class.** `OrderProcessor` validates, prices, formats and stores orders in one class. Refactor it WITHOUT changing behaviour into: `OrderValidator.validate(order)` (raises ValueError), `PriceCalculator.calculate(order)` (returns a dict with subtotal, discount, tax, total; constructor argument `tax_percent=18`), `ReceiptFormatter.format(order, prices)` (returns the receipt text) and `OrderRepository` with `save(order, prices)` and `count()`. `OrderProcessor.__init__(self, validator, calculator, formatter, repository)` only coordinates them in `process(order)` and exposes `saved_count()`. The harness checks the classes and methods exist, exercises them stand-alone, then replays JSON orders from standard input (one per line) and prints each receipt or `ERROR`.'
  languages:
  - python
  starter_code:
    python: |
      import inspect
      import json
      import sys

      class OrderProcessor:
          TAX_PERCENT = 18

          def __init__(self):
              self._saved = {}

          def process(self, order):
              items = order.get("items")
              if not items:
                  raise ValueError("order has no items")
              for name, price, qty in items:
                  if qty <= 0:
                      raise ValueError(f"bad quantity for {name}")
                  if price < 0:
                      raise ValueError(f"bad price for {name}")
              subtotal = sum(price * qty for _, price, qty in items)
              coupon = order.get("coupon")
              if coupon == "SAVE10":
                  discount = subtotal * 10 // 100
              elif coupon == "FLAT50":
                  discount = min(50, subtotal)
              else:
                  discount = 0
              tax = (subtotal - discount) * self.TAX_PERCENT // 100
              total = subtotal - discount + tax
              lines = [f"Order {order['id']}"]
              lines += [f"{name} x{qty} = {price * qty}" for name, price, qty in items]
              lines += [f"Subtotal: {subtotal}", f"Discount: {discount}", f"Tax: {tax}", f"Total: {total}"]
              self._saved[order["id"]] = total
              return "\n".join(lines)

          def saved_count(self):
              return len(self._saved)


      # === harness (do not edit) ===
      REQUIRED = {"OrderValidator": "validate", "PriceCalculator": "calculate", "ReceiptFormatter": "format", "OrderRepository": "save"}
      missing = [n for n, m in REQUIRED.items() if not callable(getattr(globals().get(n), m, None))]
      if missing or not callable(getattr(globals().get("OrderRepository"), "count", None)):
          sys.exit("split the god class first, missing: " + ", ".join(missing or ["OrderRepository.count"]))
      params = list(inspect.signature(OrderProcessor.__init__).parameters)[1:]
      if params != ["validator", "calculator", "formatter", "repository"]:
          sys.exit("OrderProcessor.__init__ must take validator, calculator, formatter, repository")

      print(json.dumps(PriceCalculator().calculate({"items": [["pen", 10, 3]], "coupon": "FLAT50"}), sort_keys=True))
      try:
          OrderValidator().validate({"items": []})
      except ValueError:
          print("validator ok")

      processor = OrderProcessor(OrderValidator(), PriceCalculator(), ReceiptFormatter(), OrderRepository())
      for raw in sys.stdin.read().splitlines():
          if not raw.strip():
              continue
          try:
              print(processor.process(json.loads(raw)))
          except ValueError as exc:
              print("ERROR:", exc)
          print("====")
      print("saved:", processor.saved_count())
  test_cases:
  - stdin: |
      {"id": 1, "items": [["pen", 10, 3], ["book", 250, 1]], "coupon": "SAVE10"}
    expected: |-
      {"discount": 30, "subtotal": 30, "tax": 0, "total": 0}
      validator ok
      Order 1
      pen x3 = 30
      book x1 = 250
      Subtotal: 280
      Discount: 28
      Tax: 45
      Total: 297
      ====
      saved: 1
    hidden: false
    weight: 1
  - stdin: |
      {"id": 2, "items": [["pen", 10, 0]]}
      {"id": 3, "items": []}
      {"id": 4, "items": [["cap", 20, 1]], "coupon": "FLAT50"}
    expected: |-
      {"discount": 30, "subtotal": 30, "tax": 0, "total": 0}
      validator ok
      ERROR: bad quantity for pen
      ====
      ERROR: order has no items
      ====
      Order 4
      cap x1 = 20
      Subtotal: 20
      Discount: 20
      Tax: 0
      Total: 0
      ====
      saved: 1
    hidden: true
    weight: 1
  - stdin: |
      {"id": 5, "items": [["tea", 99, 2]], "coupon": "NOPE"}
      {"id": 5, "items": [["tea", 99, 3]]}
      {"id": 6, "items": [["gum", -1, 1]]}
    expected: |-
      {"discount": 30, "subtotal": 30, "tax": 0, "total": 0}
      validator ok
      Order 5
      tea x2 = 198
      Subtotal: 198
      Discount: 0
      Tax: 35
      Total: 233
      ====
      Order 5
      tea x3 = 297
      Subtotal: 297
      Discount: 0
      Tax: 53
      Total: 350
      ====
      ERROR: bad price for gum
      ====
      saved: 1
    hidden: true
    weight: 1
  explanation: 'Each class now has one reason to change: rule changes (validator), pricing and tax (calculator), layout (formatter) and storage (repository). The processor depends on collaborators passed to its constructor (Dependency Inversion), so tests can inject fakes. The behaviour, including integer division in discounts and tax, is unchanged; that is what the receipts in the tests pin down.'
- id_key: d67-notification-factory
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 67 — Notification factory with a registry.** Build a registry-based factory. `@register(name)` is a class decorator that stores the class under `name` in `REGISTRY` and returns the class unchanged. `create(name)` returns a new instance or raises `UnknownChannel`. Implement `EmailNotifier` (''email''), `SmsNotifier` (''sms'') and `PushNotifier` (''push''), each with `send(message)` returning `EMAIL: <message>`, `SMS: <first 20 characters of the message>` and `PUSH: <message in upper case>`. Adding a channel must not require editing `create`: the harness registers a `slack` channel itself. Standard input has one `channel message` pair per line.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      REGISTRY = {}


      class UnknownChannel(Exception):
          pass


      def register(name):
          """Class decorator: remember the class in REGISTRY under `name`."""


      def create(name):
          """Return a new notifier for `name` or raise UnknownChannel."""


      # Write EmailNotifier, SmsNotifier and PushNotifier here, each decorated with @register(...).


      # === harness (do not edit) ===
      @register("slack")
      class SlackNotifier:
          def send(self, message):
              return f"SLACK: #{message}"


      for line in sys.stdin.read().splitlines():
          channel, _, message = line.partition(" ")
          try:
              print(create(channel).send(message))
          except UnknownChannel:
              print(f"unknown channel: {channel}")
  test_cases:
  - stdin: |
      email hello world
      sms the quick brown fox jumps over the lazy dog
      push ship it
    expected: "EMAIL: hello world\nSMS: the quick brown fox \nPUSH: SHIP IT"
    hidden: false
    weight: 1
  - stdin: |
      slack deploys
      fax hello
    expected: |-
      SLACK: #deploys
      unknown channel: fax
    hidden: true
    weight: 1
  - stdin: |
      sms short
      email a b c
      pigeon coo
      push x
    expected: |-
      SMS: short
      EMAIL: a b c
      unknown channel: pigeon
      PUSH: X
    hidden: true
    weight: 1
  explanation: 'The registry removes the if/elif chain from the factory: a new channel is one decorated class, and `create` never changes (Open/Closed). The decorator returns the class so it stays usable normally.'
- id_key: d67-singleton-config
  type: coding
  difficulty: intermediate
  points: 3
  prompt: '**Day 67 — Singleton configuration.** Make `AppConfig` a singleton: every call to `AppConfig()` returns the same object, and the initial settings dictionary is created only once even though `__init__` runs on every call. Provide `set(key, value)` and `get(key, default=None)`. Standard input commands: `set KEY VALUE`, `get KEY` (prints the value or `None`) and `same` (prints `True` when two fresh `AppConfig()` calls are the same object).'
  languages:
  - python
  starter_code:
    python: |
      import sys
      import threading

      class AppConfig:
          """Singleton application settings."""


      # === harness (do not edit) ===
      for line in sys.stdin.read().splitlines():
          parts = line.split()
          if parts[0] == "set":
              AppConfig().set(parts[1], parts[2])
          elif parts[0] == "get":
              print(AppConfig().get(parts[1]))
          elif parts[0] == "same":
              print(AppConfig() is AppConfig())
  test_cases:
  - stdin: |
      set mode prod
      get mode
      same
    expected: |-
      prod
      True
    hidden: false
    weight: 1
  - stdin: |
      get missing
      set a 1
      set a 2
      get a
    expected: |-
      None
      2
    hidden: true
    weight: 1
  - stdin: |
      set x y
      same
      get x
      get z
    expected: |-
      True
      y
      None
    hidden: true
    weight: 1
  explanation: 'Overriding `__new__` keeps `AppConfig()` call sites unchanged, and the double-checked lock makes creation thread-safe. Because `_values` is created in `__new__` rather than `__init__`, later constructor calls do not wipe the state. Singletons are global state: prefer injecting one shared instance when you can.'
- id_key: d67-query-builder
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 67 — Fluent query builder.** Implement `Query(table)` with chainable methods `select(*columns)`, `where(condition, *values)` (conditions are ANDed, values are bound parameters), `order_by(column, desc=False)` and `limit(n)`, and `build()` returning `(sql, params)`. Output shape: `SELECT <cols or *> FROM <table> [WHERE a AND b] [ORDER BY col [DESC]] [LIMIT n]`. Reject a negative or non-integer limit and an order_by column that is not a plain identifier (letters, digits, underscore, dot) with `ValueError`. `build()` must be repeatable. The harness reads one JSON spec from standard input and prints the SQL and the params, or `error`.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import re
      import sys

      class Query:
          """Fluent SELECT builder."""


      # === harness (do not edit) ===
      spec = json.loads(sys.stdin.read())
      try:
          q = Query(spec["table"])
          if spec.get("select"):
              q = q.select(*spec["select"])
          for cond, *vals in spec.get("where", []):
              q = q.where(cond, *vals)
          if "order_by" in spec:
              q = q.order_by(spec["order_by"], desc=spec.get("desc", False))
          if "limit" in spec:
              q = q.limit(spec["limit"])
          sql, params = q.build()
          print(sql)
          print(json.dumps(params))
          print(q.build() == (sql, params))
      except ValueError:
          print("error")
  test_cases:
  - stdin: '{"table": "users"}'
    expected: |-
      SELECT * FROM users
      []
      True
    hidden: false
    weight: 1
  - stdin: '{"table": "users", "select": ["id", "name"], "where": [["age > ?", 18], ["city = ?", "Pune"]], "order_by": "name", "desc": true, "limit": 10}'
    expected: |-
      SELECT id, name FROM users WHERE age > ? AND city = ? ORDER BY name DESC LIMIT 10
      [18, "Pune"]
      True
    hidden: false
    weight: 1
  - stdin: '{"table": "t", "where": [["deleted_at IS NULL"], ["id IN (?, ?)", 1, 2]], "limit": 5}'
    expected: |-
      SELECT * FROM t WHERE deleted_at IS NULL AND id IN (?, ?) LIMIT 5
      [1, 2]
      True
    hidden: true
    weight: 1
  - stdin: '{"table": "t", "order_by": "name; DROP TABLE t"}'
    expected: error
    hidden: true
    weight: 1
  - stdin: '{"table": "t", "limit": -1}'
    expected: error
    hidden: true
    weight: 1
  explanation: A builder collects optional parts and assembles them once in `build()`. Values stay out of the SQL text as bound parameters; identifiers cannot be bound, so the one identifier taken from input (order_by) is validated against a whitelist pattern. Returning `self` is what makes chaining work.
- id_key: d67-mcq-pattern-choice
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 67 — Choosing a pattern.** An `HttpRequest` has 3 required and 8 optional settings, and call sites like `HttpRequest(url, None, None, 30, True, None, ...)` are unreadable. Which creational pattern fits?'
  multiple: false
  options:
  - text: 'Singleton: share one request object'
    correct: false
  - text: 'Abstract Factory: one class per optional setting'
    correct: false
  - text: 'Builder: set optional parts step by step and create the object in `build()`'
    correct: true
  - text: 'Prototype: clone an existing request and edit it blindly'
    correct: false
  explanation: Builder (or keyword arguments plus validation in Python) removes the telescoping constructor. Factory chooses between kinds of objects; Singleton restricts to one instance.
- id_key: d68-payment-strategies
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 68 — Payment fee strategies.** Implement three strategy classes each with `fee(amount)` returning an int: `CardPayment` charges `amount * 2 // 100 + 3`, `UpiPayment` charges 0 and `WalletPayment` charges `min(50, amount // 100)`. `Checkout(strategy)` has `set_strategy(strategy)` and `total(amount)` returning amount plus the fee. `Checkout` must not branch on method names. Standard input lines are `METHOD AMOUNT`; one `Checkout` is reused and its strategy swapped per line. Output `METHOD fee=F total=T`.'
  languages:
  - python
  starter_code:
    python: |
      import inspect
      import sys

      # Write CardPayment, UpiPayment, WalletPayment and Checkout here.


      # === harness (do not edit) ===
      source = inspect.getsource(Checkout).lower()
      if "card" in source or "upi" in source or "wallet" in source:
          sys.exit("Checkout must not branch on payment method names")
      STRATEGIES = {"card": CardPayment, "upi": UpiPayment, "wallet": WalletPayment}
      checkout = None
      for line in sys.stdin.read().splitlines():
          method, amount = line.split()
          strategy = STRATEGIES[method]()
          if checkout is None:
              checkout = Checkout(strategy)
          else:
              checkout.set_strategy(strategy)
          print(f"{method} fee={strategy.fee(int(amount))} total={checkout.total(int(amount))}")
  test_cases:
  - stdin: |
      card 1000
      upi 500
      wallet 20000
    expected: |-
      card fee=23 total=1023
      upi fee=0 total=500
      wallet fee=50 total=20050
    hidden: false
    weight: 1
  - stdin: |
      wallet 150
      card 0
      wallet 999999
    expected: |-
      wallet fee=1 total=151
      card fee=3 total=3
      wallet fee=50 total=1000049
    hidden: true
    weight: 1
  - stdin: |
      upi 7
      card 12345
    expected: |-
      upi fee=0 total=7
      card fee=249 total=12594
    hidden: true
    weight: 1
  explanation: Each algorithm lives behind the same `fee()` interface and the context just delegates, so adding a payment method means adding a class (Open/Closed) instead of growing an if/elif chain.
- id_key: d68-stock-observer
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 68 — Stock price observers.** Implement the Observer pattern. `Stock(symbol, price)` has `attach(observer)`, `detach(observer)` and `set_price(new)`; observers are notified in attach order via `observer.update(symbol, old, new)` only when the price actually changed, and detaching during a notification must not break the loop. `PriceAlert(name, threshold)` calls `emit(f"ALERT {name}: {symbol} crossed {threshold} at {new}")` when the price moves from below the threshold to at-or-above it. `PriceLogger(name)` calls `emit(f"LOG {name}: {symbol} {old} -> {new}")` on every change. Input: first line `SYMBOL PRICE`, then commands `alert NAME THRESHOLD`, `log NAME`, `drop NAME`, `set PRICE`.'
  languages:
  - python
  starter_code:
    python: |
      import sys


      def emit(line):
          print(line)


      # Write Stock, PriceAlert and PriceLogger here.


      # === harness (do not edit) ===
      lines = sys.stdin.read().splitlines()
      symbol, price = lines[0].split()
      stock = Stock(symbol, int(price))
      watchers = {}
      for line in lines[1:]:
          cmd, *args = line.split()
          if cmd == "alert":
              watchers[args[0]] = PriceAlert(args[0], int(args[1]))
              stock.attach(watchers[args[0]])
          elif cmd == "log":
              watchers[args[0]] = PriceLogger(args[0])
              stock.attach(watchers[args[0]])
          elif cmd == "drop":
              stock.detach(watchers.pop(args[0]))
          elif cmd == "set":
              stock.set_price(int(args[0]))
  test_cases:
  - stdin: |
      INFY 100
      alert a 110
      log l
      set 105
      set 110
      set 110
      set 90
      set 120
    expected: |-
      LOG l: INFY 100 -> 105
      ALERT a: INFY crossed 110 at 110
      LOG l: INFY 105 -> 110
      LOG l: INFY 110 -> 90
      ALERT a: INFY crossed 110 at 120
      LOG l: INFY 90 -> 120
    hidden: false
    weight: 1
  - stdin: |
      TCS 50
      log x
      alert hi 60
      drop x
      set 61
      set 59
      set 60
    expected: |-
      ALERT hi: TCS crossed 60 at 61
      ALERT hi: TCS crossed 60 at 60
    hidden: true
    weight: 1
  - stdin: |
      WIPRO 10
      alert a 10
      alert b 20
      log z
      drop a
      set 25
      set 5
    expected: |-
      ALERT b: WIPRO crossed 20 at 25
      LOG z: WIPRO 10 -> 25
      LOG z: WIPRO 25 -> 5
    hidden: true
    weight: 1
  explanation: The subject knows only the `update` interface, never the concrete observers. Iterating over a copy of the list lets observers detach themselves while being notified, and skipping unchanged prices avoids noise.
- id_key: d68-beverage-decorator
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 68 — Beverage decorators.** Use the Decorator pattern. `Beverage` is the base class with `description()` and `cost()`. `Espresso` costs 200 with description `Espresso`. The decorators `Milk` (+40), `Sugar` (+10) and `Caramel` (+60) take a beverage, are themselves Beverages, and append ` + Milk` / ` + Sugar` / ` + Caramel` to the description. Input is one line: the base `espresso` followed by add-ons applied left to right (repeats allowed). Output the description and cost line, then whether the final object is an instance of `Beverage`.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      # Write Beverage, Espresso, Milk, Sugar and Caramel here.


      # === harness (do not edit) ===
      ADD_ONS = {"milk": Milk, "sugar": Sugar, "caramel": Caramel}
      words = sys.stdin.read().split()
      drink = Espresso()
      for word in words[1:]:
          drink = ADD_ONS[word](drink)
      print(f"{drink.description()}: {drink.cost()}")
      print(isinstance(drink, Beverage))
  test_cases:
  - stdin: |
      espresso
    expected: |-
      Espresso: 200
      True
    hidden: false
    weight: 1
  - stdin: |
      espresso milk sugar milk
    expected: |-
      Espresso + Milk + Sugar + Milk: 290
      True
    hidden: true
    weight: 1
  - stdin: |
      espresso caramel caramel sugar
    expected: |-
      Espresso + Caramel + Caramel + Sugar: 330
      True
    hidden: true
    weight: 1
  explanation: A decorator has the same interface as the thing it wraps and delegates to it, so add-ons stack in any order and number without a class for every combination.
- id_key: d68-sensor-adapter
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 68 — Sensor adapter.** The monitoring code expects objects with `celsius()` returning an int. Two vendor classes cannot be changed: `FahrenheitSensor.read_fahrenheit()` and `KelvinSensor.read_kelvin()`. Write `FahrenheitAdapter(sensor)` and `KelvinAdapter(sensor)` whose `celsius()` returns `round((f - 32) * 5 / 9)` and `round(k - 273.15)` respectively. Input lines are `f VALUE` or `k VALUE`; output `<kind> <value> -> <celsius>` per line and finally `total <sum of celsius>`.'
  languages:
  - python
  starter_code:
    python: |
      import sys


      class FahrenheitSensor:
          def __init__(self, value):
              self._value = value

          def read_fahrenheit(self):
              return self._value


      class KelvinSensor:
          def __init__(self, value):
              self._value = value

          def read_kelvin(self):
              return self._value


      # Write FahrenheitAdapter and KelvinAdapter here.


      # === harness (do not edit) ===
      def total_celsius(sensors):
          return sum(s.celsius() for s in sensors)


      sensors = []
      for line in sys.stdin.read().splitlines():
          kind, value = line.split()
          value = int(value)
          sensor = FahrenheitAdapter(FahrenheitSensor(value)) if kind == "f" else KelvinAdapter(KelvinSensor(value))
          sensors.append(sensor)
          print(f"{kind} {value} -> {sensor.celsius()}")
      print("total", total_celsius(sensors))
  test_cases:
  - stdin: |
      f 212
      k 300
      f 50
    expected: |-
      f 212 -> 100
      k 300 -> 27
      f 50 -> 10
      total 137
    hidden: false
    weight: 1
  - stdin: |
      f 100
      f 33
      k 273
    expected: |-
      f 100 -> 38
      f 33 -> 1
      k 273 -> 0
      total 39
    hidden: true
    weight: 1
  - stdin: |
      k 0
      f -40
    expected: |-
      k 0 -> -273
      f -40 -> -40
      total -313
    hidden: true
    weight: 1
  explanation: An adapter makes an incompatible interface fit the one the client expects without touching either side. Contrast with a decorator, which keeps the same interface and adds behaviour.
- id_key: d68-mcq-adapter-vs-decorator
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 68 — Pattern comparison.** What is the key difference between Adapter and Decorator?'
  multiple: false
  options:
  - text: Adapter converts one interface into a different one; Decorator keeps the same interface and adds behaviour
    correct: true
  - text: Adapter adds behaviour at runtime; Decorator changes the interface
    correct: false
  - text: They are the same pattern with different names
    correct: false
  - text: Decorator requires inheritance from a final class, Adapter never uses composition
    correct: false
  explanation: Both wrap an object. The adapter's purpose is compatibility (different interface in, expected interface out); the decorator's purpose is enrichment while remaining substitutable for the wrapped object.
- id_key: d69-lru-cache
  type: coding
  difficulty: advanced
  points: 6
  prompt: '**Day 69 — LRU cache with a doubly linked list.** Build `LRUCache(capacity)` with O(1) `get(key)` (value or -1, and the key becomes most recently used), `put(key, value)` (insert or update; at capacity evict the least recently used key) and `keys()` (list of keys from most to least recently used). Use a dict plus a doubly linked list whose nodes expose `prev` and `next`; `OrderedDict` is not allowed. A capacity below 1 raises `ValueError`. Standard input: the capacity, then commands `put K V`, `get K` and `keys`.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      class LRUCache:
          """dict + doubly linked list; no OrderedDict."""

      # === harness (do not edit) ===
      lines = sys.stdin.read().splitlines()
      try:
          cache = LRUCache(int(lines[0]))
      except ValueError:
          print("invalid capacity")
          sys.exit(0)

      for line in lines[1:]:
          cmd, *args = line.split()
          if cmd == "put":
              cache.put(args[0], int(args[1]))
          elif cmd == "get":
              print(cache.get(args[0]))
          elif cmd == "keys":
              print(" ".join(cache.keys()) or "(empty)")

      if any(type(v).__name__ == "OrderedDict" for v in vars(cache).values()):
          sys.exit("OrderedDict is not allowed")
      nodes = [n for v in vars(cache).values() if isinstance(v, dict) for n in v.values()]
      if nodes and not all(hasattr(n, "prev") and hasattr(n, "next") for n in nodes):
          sys.exit("stored nodes must expose prev and next")
  test_cases:
  - stdin: |
      2
      put a 1
      put b 2
      get a
      put c 3
      get b
      put d 4
      get a
      get c
      get d
      keys
    expected: |-
      1
      -1
      -1
      3
      4
      d c
    hidden: false
    weight: 1
  - stdin: |
      1
      put x 1
      put y 2
      get x
      get y
      keys
    expected: |-
      -1
      2
      y
    hidden: true
    weight: 1
  - stdin: |
      3
      keys
      put a 1
      put b 2
      put c 3
      put a 10
      put d 4
      get b
      get a
      keys
    expected: |-
      (empty)
      -1
      10
      a d c
    hidden: true
    weight: 1
  - stdin: |
      0
    expected: invalid capacity
    hidden: true
    weight: 1
  explanation: A hash map gives O(1) lookup of a node and the doubly linked list gives O(1) unlink and move-to-front, because with `prev`/`next` pointers a node can be removed without scanning. Sentinel head/tail nodes remove the empty-list special cases. The OrderedDict version (`move_to_end`, `popitem(last=False)`) is the same idea in a few lines.
- id_key: d69-mcq-why-doubly
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 69 — LRU design.** Why does the classic O(1) LRU cache use a doubly linked list rather than a singly linked list or a Python list?'
  multiple: false
  options:
  - text: A doubly linked list sorts keys automatically
    correct: false
  - text: Singly linked lists cannot store key-value pairs
    correct: false
  - text: A hash map locates any node in O(1) and prev/next pointers let you unlink it in O(1); a singly linked list or array needs an O(n) scan or shift
    correct: true
  - text: It makes `get` O(log n) instead of O(n)
    correct: false
  explanation: Moving an arbitrary node to the front needs its predecessor. Doubly linked nodes carry it; singly linked nodes do not, and arrays shift elements on removal.
- id_key: d70-lru-redo
  type: coding
  difficulty: advanced
  points: 6
  prompt: '**Day 70 — LRU redo, timed (30 minutes).** Redo the Day 69 cache from a blank file in 30 minutes with extra API. `LRUCache(capacity)` (ValueError below 1) with `get(key)` (value or -1, refreshes recency), `peek(key)` (value or -1, does NOT change recency), `put(key, value)` returning the evicted key or `None`, `delete(key)` returning True/False, and `stats()` returning `(hits, misses)` counted over `get` calls only (`peek` does not count). Dict plus doubly linked list with `prev`/`next` nodes; no OrderedDict. Input: capacity, then commands `put K V`, `get K`, `peek K`, `delete K`, `stats`. Output: put -> `evicted K` or `ok`; get/peek -> value or `miss`; delete -> `deleted` or `absent`; stats -> `hits=H misses=M`.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      class LRUCache:
          """Write it from scratch: dict + doubly linked list, no OrderedDict."""

      # === harness (do not edit) ===
      lines = sys.stdin.read().splitlines()
      try:
          cache = LRUCache(int(lines[0]))
      except ValueError:
          print("invalid capacity")
          sys.exit(0)

      for line in lines[1:]:
          cmd, *args = line.split()
          if cmd == "put":
              evicted = cache.put(args[0], int(args[1]))
              print("ok" if evicted is None else f"evicted {evicted}")
          elif cmd in ("get", "peek"):
              value = getattr(cache, cmd)(args[0])
              print("miss" if value == -1 else value)
          elif cmd == "delete":
              print("deleted" if cache.delete(args[0]) else "absent")
          elif cmd == "stats":
              hits, misses = cache.stats()
              print(f"hits={hits} misses={misses}")

      if any(type(v).__name__ == "OrderedDict" for v in vars(cache).values()):
          sys.exit("OrderedDict is not allowed")
      nodes = [n for v in vars(cache).values() if isinstance(v, dict) for n in v.values()]
      if nodes and not all(hasattr(n, "prev") and hasattr(n, "next") for n in nodes):
          sys.exit("stored nodes must expose prev and next")
  test_cases:
  - stdin: |
      2
      put a 1
      put b 2
      peek a
      put c 3
      get a
      get b
      stats
    expected: |-
      ok
      ok
      1
      evicted a
      miss
      2
      hits=1 misses=1
    hidden: false
    weight: 1
  - stdin: |
      2
      put a 1
      put b 2
      get a
      put c 3
      delete b
      delete a
      put d 4
      put e 5
      put f 6
      stats
    expected: |-
      ok
      ok
      1
      evicted b
      absent
      deleted
      ok
      evicted c
      evicted d
      hits=1 misses=0
    hidden: true
    weight: 1
  - stdin: |
      1
      put a 1
      put a 2
      get a
      put b 3
      get a
      peek b
      stats
    expected: |-
      ok
      ok
      2
      evicted a
      miss
      3
      hits=1 misses=1
    hidden: true
    weight: 1
  - stdin: |
      -3
    expected: invalid capacity
    hidden: true
    weight: 1
  explanation: '`peek` must read without touching the list; `delete` must unlink the node and remove it from the dict; `put` of an existing key never evicts. If you needed more than 30 minutes, note which method slowed you down and redo that part tomorrow.'
- id_key: d70-mcq-srp-fix
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 70 — SOLID revision.** `UserManager` registers users, sends welcome e-mails and exports users to CSV. What is the best refactor?'
  multiple: false
  options:
  - text: Keep one class but add comments marking each section
    correct: false
  - text: Make all three methods static
    correct: false
  - text: Create a subclass per responsibility and have each override every method
    correct: false
  - text: Split it into a registration service, an e-mail sender and a CSV exporter, each with one reason to change
    correct: true
  explanation: 'Single Responsibility: separate the parts that change for different reasons. Comments and static methods keep the coupling.'
- id_key: d70-mcq-ocp-fix
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 70 — SOLID revision.** Discounts are computed with `if customer.type == ''student'': ... elif customer.type == ''senior'': ...`, and every new customer type means editing this function. Which change honours Open/Closed best?'
  multiple: false
  options:
  - text: Define a discount interface (`Discount.apply(price)`) with one class per customer type and select it from a registry
    correct: true
  - text: Add another elif branch and a unit test
    correct: false
  - text: Store the discount percentages in a global variable
    correct: false
  - text: Move the if/elif chain into a try/except
    correct: false
  explanation: New behaviour should arrive as new code, not as edits to tested code. Polymorphism (or a table of strategies) makes the function closed for modification.
- id_key: d70-mcq-lsp-rectangle
  type: mcq
  difficulty: advanced
  points: 1
  prompt: '**Day 70 — SOLID revision.** `Square(Rectangle)` overrides `set_width` so it also changes the height. A client does `r.set_width(5); r.set_height(4); assert r.area() == 20`. Given a Square, it fails. What is the right conclusion?'
  multiple: false
  options:
  - text: The client is wrong, because a square is a rectangle in mathematics, so no change is needed
    correct: false
  - text: Open/Closed is violated, so add a third class
    correct: false
  - text: Dependency Inversion is violated, so inject the dimensions
    correct: false
  - text: Liskov Substitution is violated; Square should not be modelled as a mutable subtype of Rectangle
    correct: true
  explanation: A subtype must honour the base type's contract (width and height vary independently). Prefer immutable shapes or a common Shape interface.
- id_key: d70-mcq-dip-test
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 70 — SOLID revision.** Which change is dependency injection that improves testability?'
  multiple: false
  options:
  - text: '`OrderService.__init__(self, notifier)` receives any object with `send()`, and tests pass a fake notifier'
    correct: true
  - text: '`OrderService` imports `SmtpNotifier` and calls it directly'
    correct: false
  - text: '`OrderService` creates `SmtpNotifier()` in a module-level global'
    correct: false
  - text: '`OrderService` subclasses `SmtpNotifier`'
    correct: false
  explanation: The high-level class depends on an abstraction supplied from outside. Direct construction or inheritance hard-wires the concrete implementation.
- id_key: d70-mcq-isp-split
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 70 — SOLID revision.** A `Machine` interface has `print()`, `scan()` and `fax()`; a basic printer must implement `scan` and `fax` as no-ops. Splitting it into `Printer`, `Scanner` and `FaxSender` follows which principle, and why does it help?'
  multiple: false
  options:
  - text: Single Responsibility only; it reduces file size
    correct: false
  - text: Open/Closed; it prevents all future changes
    correct: false
  - text: Dependency Inversion; it removes the need for interfaces
    correct: false
  - text: Interface Segregation; classes implement only the capabilities they really have, so no method lies
    correct: true
  explanation: Fat interfaces force empty or throwing methods and make clients depend on things they never call. Small role interfaces fix that.
---

# Days 64-70: DB design and LLD start

Each coding exercise is a complete Python program: you fill in the marked part, **Run** checks the visible cases and **Submit** adds the hidden ones. The harness prints facts about your solution (who won a race, which scenario was rejected, whether the plan used the index), so a passing run proves behaviour, not just that code exists.

## Day 64 - Transactions and race conditions

- Fix the double booking: five or more threads fight for one seat while every read sleeps 50 ms; exactly one may win, the stored owner must be the winner and no other seat may change. Auto-checked, three cases up to 10 contenders.
- Three multiple-choice questions: non-repeatable read vs isolation level, what `select_for_update` guarantees, deadlock prevention by lock ordering.
- Definition of done (not auto-checked): in a Django shell on PostgreSQL, reproduce the same race with two terminals (without `select_for_update`), then fix it with `transaction.atomic()` plus `select_for_update()` and write down which isolation level you ran under.

## Day 65 - Schema design

- Three multiple-choice questions (shared vs schema-per-tenant, composite foreign key, tenant-first index) and a DDL task whose harness fires six insert scenarios (cross-tenant task, duplicate name within and across tenants, unknown or NULL tenant). Auto-checked.
- Definition of done (not auto-checked): draw the full multi-tenant schema for a SaaS you know (tenants, users, memberships, one domain entity with child rows), list the indexes with their column order, and explain out loud for two minutes why you chose shared tables, what you would do for one huge tenant, and how you would restore a single tenant.

## Day 66 - SOLID

- Five spot-the-violation questions (SRP, OCP, LSP, ISP, DIP) and a behaviour-preserving refactor of a god class. The harness checks that the four collaborator classes and constructor injection exist, calls them stand-alone and replays orders. Auto-checked.
- Definition of done (not auto-checked): take one 200-line class from your own code, list its responsibilities in a comment, split it, and keep the existing tests green with no behaviour change.

## Day 67 - Patterns 1

- Notification factory with a decorator registry (the harness registers a fourth channel itself), thread-safe singleton config, a fluent query builder with identifier validation, and one pattern-choice question. Auto-checked.

## Day 68 - Patterns 2

- Strategy (payment fees), Observer (stock alerts with safe detaching), Decorator (beverage add-ons), Adapter (vendor sensors) and an Adapter-vs-Decorator question. Auto-checked.

## Day 69 - LRU cache

- Dict plus doubly linked list with O(1) operations, explicit `prev`/`next` nodes and no `OrderedDict`; the harness verifies both rules. One multiple-choice question on why the list is doubly linked. Auto-checked.
- Definition of done (not auto-checked): write a second version with `OrderedDict`, then write three tests (capacity 1, updating an existing key, recency after `get`) and compare the two versions on the same inputs.

## Day 70 - Revision

- Timed redo of the LRU cache with `peek`, `delete`, eviction reporting and hit/miss stats; set a 30-minute timer. Auto-checked.
- Five SOLID refactoring questions that use scenarios different from Day 66.
- Definition of done (not auto-checked): explain SOLID out loud for five minutes using one example of your own per principle.
