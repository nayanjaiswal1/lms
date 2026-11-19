---
kind: quiz
id_key: interview-prep-45/code-comeback/django-drf
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — Django & DRF (Days 43–49)
position: 8
estimated_minutes: 420
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 420
questions:
- id_key: d43-library-schema
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 43 — Library schema constraints.** Express the library data model (the Django models you would write) as SQLite DDL. Fill `SCHEMA` so that:

    - `author(id INTEGER PRIMARY KEY, name TEXT NOT NULL)`
    - `book(id, title NOT NULL, isbn NOT NULL UNIQUE, author_id NOT NULL -> author, copies INTEGER NOT NULL DEFAULT 1 and never negative)`
    - `member(id, email NOT NULL UNIQUE, name NOT NULL)`
    - `loan(id, book_id NOT NULL -> book, member_id NOT NULL -> member, loaned_on TEXT NOT NULL, returned_on TEXT NULL)`; `returned_on`, when set, may not be earlier than `loaned_on`; a book may have at most one open loan (`returned_on IS NULL`) at a time.
    - Deleting a row that is still referenced must fail (no `ON DELETE CASCADE`).

    The runner enables foreign keys, executes your schema, then runs every stdin line as one SQL statement and prints `OK` or `ERR` (an integrity violation) per line.
  languages:
  - python
  starter_code:
    python: |
      import sqlite3
      import sys

      SCHEMA = """
      -- Write the CREATE TABLE / CREATE UNIQUE INDEX statements here.
      """

      conn = sqlite3.connect(":memory:")
      conn.execute("PRAGMA foreign_keys = ON")
      conn.executescript(SCHEMA)

      for line in sys.stdin.read().splitlines():
          if not line.strip():
              continue
          try:
              conn.execute(line)
              print("OK")
          except sqlite3.IntegrityError:
              print("ERR")
  test_cases:
  - stdin: |
      INSERT INTO author(id, name) VALUES (1, 'Le Guin')
      INSERT INTO author(id, name) VALUES (2, NULL)
      INSERT INTO book(id, title, isbn, author_id) VALUES (1, 'The Dispossessed', '9780061054884', 1)
      INSERT INTO book(id, title, isbn, author_id) VALUES (2, 'Clone', '9780061054884', 1)
      INSERT INTO book(id, title, isbn, author_id) VALUES (3, 'Ghost', '9780000000001', 99)
      INSERT INTO book(id, title, isbn, author_id, copies) VALUES (4, 'Neg', '9780000000002', 1, -1)
    expected: |-
      OK
      ERR
      OK
      ERR
      ERR
      ERR
    hidden: false
    weight: 1
  - stdin: |
      INSERT INTO author(id, name) VALUES (1, 'A')
      INSERT INTO book(id, title, isbn, author_id) VALUES (1, 'B', '111', 1)
      INSERT INTO member(id, email, name) VALUES (1, 'x@y.z', 'X')
      INSERT INTO member(id, email, name) VALUES (2, 'x@y.z', 'Y')
      INSERT INTO loan(id, book_id, member_id, loaned_on) VALUES (1, 1, 1, '2024-01-10')
      INSERT INTO loan(id, book_id, member_id, loaned_on) VALUES (2, 1, 1, '2024-01-11')
      INSERT INTO loan(id, book_id, member_id, loaned_on, returned_on) VALUES (3, 1, 1, '2024-01-12', '2024-01-01')
      UPDATE loan SET returned_on = '2024-02-01' WHERE id = 1
      INSERT INTO loan(id, book_id, member_id, loaned_on) VALUES (4, 1, 1, '2024-02-02')
      INSERT INTO loan(id, book_id, member_id, loaned_on) VALUES (5, 1, 77, '2024-02-03')
    expected: |-
      OK
      OK
      OK
      ERR
      OK
      ERR
      ERR
      OK
      OK
      ERR
    hidden: true
    weight: 1
  - stdin: |
      INSERT INTO author(id, name) VALUES (1, 'A')
      INSERT INTO book(id, title, isbn, author_id) VALUES (1, 'B', '111', 1)
      UPDATE book SET copies = copies - 2 WHERE id = 1
      DELETE FROM author WHERE id = 1
      DELETE FROM book WHERE id = 1
      DELETE FROM author WHERE id = 1
    expected: |-
      OK
      OK
      ERR
      ERR
      OK
      OK
    hidden: true
    weight: 1
  explanation: A UNIQUE constraint on isbn and email, NOT NULL foreign keys, a CHECK on copies and on the loan dates, and a partial unique index (WHERE returned_on IS NULL) for the one-open-loan rule. Default foreign keys are RESTRICT-like, which is why deleting a referenced author or book fails.
- id_key: d43-on-delete
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A `Loan` model has `member = ForeignKey(Member, ...)`. The library must keep every loan record for audits, even if someone tries to delete a member. Which `on_delete` fits?
  multiple: false
  options:
  - text: '`models.CASCADE`, deleting the member also deletes the loans.'
    correct: false
  - text: '`models.PROTECT`, deleting a member with loans raises `ProtectedError`.'
    correct: true
  - text: '`models.SET_NULL` on the existing non-null field.'
    correct: false
  - text: '`models.DO_NOTHING`, Django removes the database constraint.'
    correct: false
  explanation: PROTECT refuses the delete while loans exist. CASCADE destroys the audit trail, SET_NULL needs `null=True`, and DO_NOTHING leaves integrity to the database, which will raise an IntegrityError at the DB level instead of a clean ORM error.
- id_key: d44-orm-filters
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 44 — ORM filters: filter, Q, F, exclude.** The database has `customer(id, name, city, vip)`, `product(id, name, price_cents, stock, min_stock)`, `orders(id, customer_id, status, total_cents, created_on)` and `order_item(order_id, product_id, qty)`. Fill `QUERIES` with SQL strings; stdin is `{"q": "<key>", "params": [...]}` and the runner prints the result rows as a JSON list of lists using `?` placeholders for params. Every query must have the exact ORDER BY given, since rows are compared as-is.

    - `q1`: orders with `status = ?`; columns `id, total_cents`; order by `id`.
    - `q2`: `Q(city=?) | Q(vip=1)`; columns `id, name`; order by `id`.
    - `q3`: `filter(price_cents__range=(?, ?), stock__gt=0).exclude(name__startswith...)` as `name NOT LIKE ?`; column `name`; order by `price_cents DESC, id`.
    - `q4`: `F`-style column comparison, products with `stock < min_stock`; columns `name, min_stock - stock`; order by `name`.
    - `q5`: order items whose `qty` exceeds the joined product's `stock`; columns `order_id, product name, qty`; order by `order_id, product name`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE customer(id INTEGER PRIMARY KEY, name TEXT, city TEXT, vip INTEGER);
      CREATE TABLE product(id INTEGER PRIMARY KEY, name TEXT, price_cents INTEGER, stock INTEGER, min_stock INTEGER);
      CREATE TABLE orders(id INTEGER PRIMARY KEY, customer_id INTEGER, status TEXT, total_cents INTEGER, created_on TEXT);
      CREATE TABLE order_item(order_id INTEGER, product_id INTEGER, qty INTEGER);
      """)
      conn.executemany("INSERT INTO customer VALUES (?,?,?,?)", [
          (1, "Asha", "Pune", 1), (2, "Bilal", "Delhi", 0), (3, "Chen", "Pune", 0),
          (4, "Dev", "Mumbai", 1), (5, "Esha", "Delhi", 0), (6, "Farid", "Chennai", 0)])
      conn.executemany("INSERT INTO product VALUES (?,?,?,?,?)", [
          (1, "Keyboard", 2500, 10, 5), (2, "Mouse", 900, 3, 5), (3, "Monitor", 12000, 0, 2),
          (4, "Cable", 300, 50, 20), (5, "Webcam", 4000, 4, 4), (6, "Dock", 8000, 2, 3)])
      conn.executemany("INSERT INTO orders VALUES (?,?,?,?,?)", [
          (1, 1, "paid", 3400, "2024-01-05"), (2, 1, "paid", 12000, "2024-02-11"),
          (3, 2, "pending", 900, "2024-02-12"), (4, 3, "paid", 2800, "2024-03-01"),
          (5, 3, "cancelled", 4000, "2024-03-02"), (6, 3, "paid", 8300, "2024-03-15"),
          (7, 4, "shipped", 16000, "2024-03-20"), (8, 1, "shipped", 300, "2024-04-01"),
          (9, 5, "paid", 5000, "2024-04-02"), (10, 4, "pending", 2500, "2024-04-03")])
      conn.executemany("INSERT INTO order_item VALUES (?,?,?)", [
          (1, 1, 1), (1, 2, 1), (2, 3, 1), (2, 2, 5), (3, 2, 1), (4, 4, 4), (4, 2, 2), (5, 5, 1),
          (6, 6, 1), (6, 4, 1), (7, 3, 1), (7, 5, 1), (7, 2, 6), (8, 4, 1), (9, 1, 2), (9, 4, 4), (10, 1, 1)])

      QUERIES = {
          "q1": "",  # filter(status=?): columns id, total_cents ORDER BY id
          "q2": "",  # Q(city=?) | Q(vip=1): id, name ORDER BY id
          "q3": "",  # price_cents BETWEEN ? AND ?, stock > 0, exclude name LIKE ?: name ORDER BY price_cents DESC, id
          "q4": "",  # F-style: products where stock < min_stock: name, min_stock - stock ORDER BY name
          "q5": "",  # F-style: order items with qty > the product's stock: order_id, product name, qty ORDER BY order_id, product name
      }

      req = json.loads(sys.stdin.read())
      rows = conn.execute(QUERIES[req["q"]], req["params"]).fetchall()
      print(json.dumps([list(r) for r in rows]))
  test_cases:
  - stdin: '{"q": "q1", "params": ["paid"]}'
    expected: '[[1, 3400], [2, 12000], [4, 2800], [6, 8300], [9, 5000]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q2", "params": ["Delhi"]}'
    expected: '[[1, "Asha"], [2, "Bilal"], [4, "Dev"], [5, "Esha"]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q3", "params": [800, 9000, "%o%"]}'
    expected: '[["Webcam"]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q4", "params": []}'
    expected: '[["Dock", 1], ["Monitor", 2], ["Mouse", 2]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q5", "params": []}'
    expected: '[[2, "Monitor", 1], [2, "Mouse", 5], [7, "Monitor", 1], [7, "Mouse", 6]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q1", "params": ["shipped"]}'
    expected: '[[7, 16000], [8, 300]]'
    hidden: true
    weight: 1
  explanation: Q objects map to OR/AND/NOT in the WHERE clause, F expressions compare two columns of the same row (or a joined row) without pulling data into Python.
- id_key: d44-orm-aggregates
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 44 — annotate and aggregate.** The database has `customer(id, name, city, vip)`, `product(id, name, price_cents, stock, min_stock)`, `orders(id, customer_id, status, total_cents, created_on)` and `order_item(order_id, product_id, qty)`. Fill `QUERIES` with SQL strings; stdin is `{"q": "<key>", "params": [...]}` and the runner prints the result rows as a JSON list of lists using `?` placeholders for params. Every query must have the exact ORDER BY given, since rows are compared as-is.

    - `q6`: `annotate(n=Count('orders'))` for every customer including those with none (LEFT JOIN); columns `name, n`; order by `name`.
    - `q7`: the same annotation filtered with `n >= ?` (HAVING); columns `name, n`; order by `name`.
    - `q8`: `aggregate(...)` over orders with `status = ?`: one row `COUNT(*), SUM(total_cents), MIN(total_cents), MAX(total_cents)`.
    - `q9`: per-status revenue with `SUM(total_cents) > ?`; columns `status, revenue`; order by `status`.
    - `q10`: best sellers; columns `product name, sold` where `sold` is the sum of `qty`; order by `sold DESC, name`; `LIMIT ?`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE customer(id INTEGER PRIMARY KEY, name TEXT, city TEXT, vip INTEGER);
      CREATE TABLE product(id INTEGER PRIMARY KEY, name TEXT, price_cents INTEGER, stock INTEGER, min_stock INTEGER);
      CREATE TABLE orders(id INTEGER PRIMARY KEY, customer_id INTEGER, status TEXT, total_cents INTEGER, created_on TEXT);
      CREATE TABLE order_item(order_id INTEGER, product_id INTEGER, qty INTEGER);
      """)
      conn.executemany("INSERT INTO customer VALUES (?,?,?,?)", [
          (1, "Asha", "Pune", 1), (2, "Bilal", "Delhi", 0), (3, "Chen", "Pune", 0),
          (4, "Dev", "Mumbai", 1), (5, "Esha", "Delhi", 0), (6, "Farid", "Chennai", 0)])
      conn.executemany("INSERT INTO product VALUES (?,?,?,?,?)", [
          (1, "Keyboard", 2500, 10, 5), (2, "Mouse", 900, 3, 5), (3, "Monitor", 12000, 0, 2),
          (4, "Cable", 300, 50, 20), (5, "Webcam", 4000, 4, 4), (6, "Dock", 8000, 2, 3)])
      conn.executemany("INSERT INTO orders VALUES (?,?,?,?,?)", [
          (1, 1, "paid", 3400, "2024-01-05"), (2, 1, "paid", 12000, "2024-02-11"),
          (3, 2, "pending", 900, "2024-02-12"), (4, 3, "paid", 2800, "2024-03-01"),
          (5, 3, "cancelled", 4000, "2024-03-02"), (6, 3, "paid", 8300, "2024-03-15"),
          (7, 4, "shipped", 16000, "2024-03-20"), (8, 1, "shipped", 300, "2024-04-01"),
          (9, 5, "paid", 5000, "2024-04-02"), (10, 4, "pending", 2500, "2024-04-03")])
      conn.executemany("INSERT INTO order_item VALUES (?,?,?)", [
          (1, 1, 1), (1, 2, 1), (2, 3, 1), (2, 2, 5), (3, 2, 1), (4, 4, 4), (4, 2, 2), (5, 5, 1),
          (6, 6, 1), (6, 4, 1), (7, 3, 1), (7, 5, 1), (7, 2, 6), (8, 4, 1), (9, 1, 2), (9, 4, 4), (10, 1, 1)])

      QUERIES = {
          "q6": "",  # annotate(n=Count('orders')): name, order count for EVERY customer ORDER BY name
          "q7": "",  # same annotation filtered with n >= ?: name, n ORDER BY name
          "q8": "",  # aggregate for status = ?: COUNT, SUM, MIN, MAX of total_cents (one row)
          "q9": "",  # per-status revenue SUM(total_cents) keeping only revenue > ?: status, sum ORDER BY status
          "q10": "",  # top sellers: product name, SUM(qty) as sold ORDER BY sold DESC, name LIMIT ?
      }

      req = json.loads(sys.stdin.read())
      rows = conn.execute(QUERIES[req["q"]], req["params"]).fetchall()
      print(json.dumps([list(r) for r in rows]))
  test_cases:
  - stdin: '{"q": "q6", "params": []}'
    expected: '[["Asha", 3], ["Bilal", 1], ["Chen", 3], ["Dev", 2], ["Esha", 1], ["Farid", 0]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q7", "params": [2]}'
    expected: '[["Asha", 3], ["Chen", 3], ["Dev", 2]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q8", "params": ["paid"]}'
    expected: '[[5, 31500, 2800, 12000]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q9", "params": [5000]}'
    expected: '[["paid", 31500], ["shipped", 16300]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q10", "params": [3]}'
    expected: '[["Mouse", 15], ["Cable", 10], ["Keyboard", 4]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q7", "params": [3]}'
    expected: '[["Asha", 3], ["Chen", 3]]'
    hidden: true
    weight: 1
  explanation: annotate adds a per-row aggregate through GROUP BY, aggregate collapses to one row, and filtering on an annotation becomes HAVING. LEFT JOIN keeps customers with zero orders.
- id_key: d44-orm-values-distinct
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 44 — values, distinct, exclude, slicing.** The database has `customer(id, name, city, vip)`, `product(id, name, price_cents, stock, min_stock)`, `orders(id, customer_id, status, total_cents, created_on)` and `order_item(order_id, product_id, qty)`. Fill `QUERIES` with SQL strings; stdin is `{"q": "<key>", "params": [...]}` and the runner prints the result rows as a JSON list of lists using `?` placeholders for params. Every query must have the exact ORDER BY given, since rows are compared as-is.

    - `q11`: `values('name', 'city')` ordered by `id`.
    - `q12`: `values_list('city', flat=True).distinct()` ordered by `city`; one column.
    - `q13`: distinct customers (`id, name`) that bought a product named `?`, joining through orders and items; order by `id`.
    - `q14`: `exclude`-style anti-join: customers (`name`) that have no order with `status = ?`; order by `name`.
    - `q15`: pagination slice `qs[offset:offset+limit]`: `id, created_on`; order by `created_on DESC, id DESC`; params `[limit, offset]`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE customer(id INTEGER PRIMARY KEY, name TEXT, city TEXT, vip INTEGER);
      CREATE TABLE product(id INTEGER PRIMARY KEY, name TEXT, price_cents INTEGER, stock INTEGER, min_stock INTEGER);
      CREATE TABLE orders(id INTEGER PRIMARY KEY, customer_id INTEGER, status TEXT, total_cents INTEGER, created_on TEXT);
      CREATE TABLE order_item(order_id INTEGER, product_id INTEGER, qty INTEGER);
      """)
      conn.executemany("INSERT INTO customer VALUES (?,?,?,?)", [
          (1, "Asha", "Pune", 1), (2, "Bilal", "Delhi", 0), (3, "Chen", "Pune", 0),
          (4, "Dev", "Mumbai", 1), (5, "Esha", "Delhi", 0), (6, "Farid", "Chennai", 0)])
      conn.executemany("INSERT INTO product VALUES (?,?,?,?,?)", [
          (1, "Keyboard", 2500, 10, 5), (2, "Mouse", 900, 3, 5), (3, "Monitor", 12000, 0, 2),
          (4, "Cable", 300, 50, 20), (5, "Webcam", 4000, 4, 4), (6, "Dock", 8000, 2, 3)])
      conn.executemany("INSERT INTO orders VALUES (?,?,?,?,?)", [
          (1, 1, "paid", 3400, "2024-01-05"), (2, 1, "paid", 12000, "2024-02-11"),
          (3, 2, "pending", 900, "2024-02-12"), (4, 3, "paid", 2800, "2024-03-01"),
          (5, 3, "cancelled", 4000, "2024-03-02"), (6, 3, "paid", 8300, "2024-03-15"),
          (7, 4, "shipped", 16000, "2024-03-20"), (8, 1, "shipped", 300, "2024-04-01"),
          (9, 5, "paid", 5000, "2024-04-02"), (10, 4, "pending", 2500, "2024-04-03")])
      conn.executemany("INSERT INTO order_item VALUES (?,?,?)", [
          (1, 1, 1), (1, 2, 1), (2, 3, 1), (2, 2, 5), (3, 2, 1), (4, 4, 4), (4, 2, 2), (5, 5, 1),
          (6, 6, 1), (6, 4, 1), (7, 3, 1), (7, 5, 1), (7, 2, 6), (8, 4, 1), (9, 1, 2), (9, 4, 4), (10, 1, 1)])

      QUERIES = {
          "q11": "",  # values('name','city'): name, city ORDER BY id
          "q12": "",  # values_list('city', flat=True).distinct(): city ORDER BY city
          "q13": "",  # distinct customers who ordered the product named ?: id, name ORDER BY id
          "q14": "",  # customers with NO order whose status is ?: name ORDER BY name
          "q15": "",  # latest orders: id, created_on ORDER BY created_on DESC, id DESC LIMIT ? OFFSET ?
      }

      req = json.loads(sys.stdin.read())
      rows = conn.execute(QUERIES[req["q"]], req["params"]).fetchall()
      print(json.dumps([list(r) for r in rows]))
  test_cases:
  - stdin: '{"q": "q11", "params": []}'
    expected: '[["Asha", "Pune"], ["Bilal", "Delhi"], ["Chen", "Pune"], ["Dev", "Mumbai"], ["Esha", "Delhi"], ["Farid", "Chennai"]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q12", "params": []}'
    expected: '[["Chennai"], ["Delhi"], ["Mumbai"], ["Pune"]]'
    hidden: false
    weight: 1
  - stdin: '{"q": "q13", "params": ["Mouse"]}'
    expected: '[[1, "Asha"], [2, "Bilal"], [3, "Chen"], [4, "Dev"]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q14", "params": ["paid"]}'
    expected: '[["Bilal"], ["Dev"], ["Farid"]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q15", "params": [3, 2]}'
    expected: '[[8, "2024-04-01"], [7, "2024-03-20"], [6, "2024-03-15"]]'
    hidden: true
    weight: 1
  - stdin: '{"q": "q13", "params": ["Dock"]}'
    expected: '[[3, "Chen"]]'
    hidden: true
    weight: 1
  explanation: DISTINCT removes the duplicate rows a join produces, NOT EXISTS is the safe anti-join (NOT IN breaks with NULLs), and LIMIT/OFFSET is what a queryset slice compiles to.
- id_key: d45-fix-n-plus-one
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 45 — Fix the N+1.** The starter loads every author and then queries books once per author (1 + N queries), the classic mistake `select_related` / `prefetch_related` exist to prevent. A trace callback counts the `SELECT` statements. Rewrite `books_by_author` with a single JOIN (or one `IN (...)` batch) so at most 2 SELECTs run while the returned structure stays identical.

    Input: one integer N (number of authors). Output: the JSON result line, then `within budget` or `too many queries: K`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      n = int(sys.stdin.read())
      conn = sqlite3.connect(":memory:")
      conn.executescript("""
      CREATE TABLE author(id INTEGER PRIMARY KEY, name TEXT);
      CREATE TABLE book(id INTEGER PRIMARY KEY, author_id INTEGER, title TEXT);
      """)
      for a in range(1, n + 1):
          conn.execute("INSERT INTO author VALUES (?, ?)", (a, f"author{a}"))
          for b in range(a % 3):
              conn.execute("INSERT INTO book VALUES (?, ?, ?)", (a * 10 + b, a, f"book{a}-{b}"))

      queries = []
      conn.set_trace_callback(lambda sql: queries.append(sql) if sql.lstrip().upper().startswith("SELECT") else None)


      def books_by_author(conn):
          """Return [[author_name, [titles ordered by book id]], ...] ordered by author id.
          Authors without books get []. This version issues 1 + N queries: rewrite it
          with one JOIN or one IN batch so at most 2 SELECTs run."""
          result = []
          for aid, name in conn.execute("SELECT id, name FROM author ORDER BY id").fetchall():
              titles = [t for (t,) in conn.execute("SELECT title FROM book WHERE author_id = ? ORDER BY id", (aid,))]
              result.append([name, titles])
          return result

      print(json.dumps(books_by_author(conn)))
      print("within budget" if len(queries) <= 2 else f"too many queries: {len(queries)}")
  test_cases:
  - stdin: |
      5
    expected: |-
      [["author1", ["book1-0"]], ["author2", ["book2-0", "book2-1"]], ["author3", []], ["author4", ["book4-0"]], ["author5", ["book5-0", "book5-1"]]]
      within budget
    hidden: false
    weight: 1
  - stdin: |
      1
    expected: |-
      [["author1", ["book1-0"]]]
      within budget
    hidden: false
    weight: 1
  - stdin: |
      0
    expected: |-
      []
      within budget
    hidden: true
    weight: 1
  - stdin: |
      12
    expected: |-
      [["author1", ["book1-0"]], ["author2", ["book2-0", "book2-1"]], ["author3", []], ["author4", ["book4-0"]], ["author5", ["book5-0", "book5-1"]], ["author6", []], ["author7", ["book7-0"]], ["author8", ["book8-0", "book8-1"]], ["author9", []], ["author10", ["book10-0"]], ["author11", ["book11-0", "book11-1"]], ["author12", []]]
      within budget
    hidden: true
    weight: 1
  explanation: The loop turns N authors into N extra round trips. A LEFT JOIN returns all rows in one query (the select_related shape); an `IN (ids)` second query, grouped in Python, is the prefetch_related shape. LEFT JOIN is needed so authors without books are not dropped.
- id_key: d45-select-vs-prefetch
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A serializer lists each `Book` with its `author` (ForeignKey) and its `tags` (ManyToMany). Which queryset avoids N+1 correctly?
  multiple: false
  options:
  - text: '`Book.objects.prefetch_related(''author'').select_related(''tags'')`'
    correct: false
  - text: '`Book.objects.select_related(''author'').prefetch_related(''tags'')`'
    correct: true
  - text: '`Book.objects.select_related(''author'', ''tags'')`'
    correct: false
  - text: '`Book.objects.all()` with `.count()` on each relation.'
    correct: false
  explanation: select_related follows single-valued relations (FK, OneToOne) with a SQL JOIN in the same query. prefetch_related handles many-valued relations (M2M, reverse FK) with one extra query per relation and joins in Python. select_related on a M2M raises an error.
- id_key: d46-validate-book
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 46 — Serializer validation.** Mimic a DRF `BookSerializer.validate()`. Read one JSON object and print a JSON object `{field: [message]}` with only the failing fields, in this key order: `title, isbn, year, price, discount, non_field_errors`. Print `{}` when valid. One message per field, the first rule that fails:

    - `title` (required): missing or null `This field is required.`; not a string `Not a valid string.`; blank after strip `This field may not be blank.`; stripped length over 100 `Ensure this field has no more than 100 characters.`
    - `isbn` (required): missing or null `This field is required.`; otherwise must be a string of exactly 13 digits, else `ISBN must be 13 digits.`
    - `year` (optional): must be an integer, not a boolean, else `A valid integer is required.`; outside 1450..2100 `Year must be between 1450 and 2100.`
    - `price` (required): missing or null `This field is required.`; not a number (bool is not a number) `A valid number is required.`; negative `Ensure this value is greater than or equal to 0.`
    - `discount` (optional): not a number `A valid number is required.`; negative `Ensure this value is greater than or equal to 0.`
    - Object level, only when there are no field errors: `discount` greater than `price` gives `non_field_errors: ["Discount cannot exceed price."]`.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      data = json.loads(sys.stdin.read())
      errors = {}

      # Field-level checks first, then the object-level check, then print the errors dict.
      print(json.dumps(errors))
  test_cases:
  - stdin: '{"title": "Dune", "isbn": "9780441013593", "year": 1965, "price": 10}'
    expected: '{}'
    hidden: false
    weight: 1
  - stdin: '{"title": "  ", "isbn": "978044101359", "year": true, "price": "x"}'
    expected: '{"title": ["This field may not be blank."], "isbn": ["ISBN must be 13 digits."], "year": ["A valid integer is required."], "price": ["A valid number is required."]}'
    hidden: false
    weight: 1
  - stdin: '{"title": "Dune", "isbn": "9780441013593", "price": 10, "discount": 12}'
    expected: '{"non_field_errors": ["Discount cannot exceed price."]}'
    hidden: true
    weight: 1
  - stdin: '{"isbn": 9780441013593, "year": 1200, "price": -1, "discount": "a"}'
    expected: '{"title": ["This field is required."], "isbn": ["ISBN must be 13 digits."], "year": ["Year must be between 1450 and 2100."], "price": ["Ensure this value is greater than or equal to 0."], "discount": ["A valid number is required."]}'
    hidden: true
    weight: 1
  - stdin: '{"title": "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx", "isbn": "9780441013593", "price": 0, "discount": 0.0}'
    expected: '{"title": ["Ensure this field has no more than 100 characters."]}'
    hidden: true
    weight: 1
  explanation: 'Collect every field''s first error before running object-level validation, as DRF does: validate() only runs when field validation passed. Remember bool is an int subclass in Python.'
- id_key: d46-nested-serializer
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 46 — Nested serialization.** Input: `{"authors": [{"id", "name"}], "books": [{"id", "title", "author_id", "price"}]}` (prices are integers). Print a JSON list, one entry per author ordered by author `id`, shaped `{"id", "name", "books": [{"id", "title"}], "book_count", "total_price"}`. Books are ordered by `title` case-insensitively then `id`; `total_price` is the sum of that author''s book prices (0 if none). Books pointing at an unknown author are ignored. Key order exactly as shown.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      data = json.loads(sys.stdin.read())

      # Build the nested representation and print it as JSON.
  test_cases:
  - stdin: '{"authors": [{"id": 2, "name": "B"}, {"id": 1, "name": "A"}], "books": [{"id": 1, "title": "zed", "author_id": 1, "price": 10}, {"id": 2, "title": "Alpha", "author_id": 1, "price": 5}, {"id": 3, "title": "m", "author_id": 2, "price": 7}]}'
    expected: '[{"id": 1, "name": "A", "books": [{"id": 2, "title": "Alpha"}, {"id": 1, "title": "zed"}], "book_count": 2, "total_price": 15}, {"id": 2, "name": "B", "books": [{"id": 3, "title": "m"}], "book_count": 1, "total_price": 7}]'
    hidden: false
    weight: 1
  - stdin: '{"authors": [{"id": 1, "name": "A"}], "books": []}'
    expected: '[{"id": 1, "name": "A", "books": [], "book_count": 0, "total_price": 0}]'
    hidden: false
    weight: 1
  - stdin: '{"authors": [{"id": 1, "name": "A"}], "books": [{"id": 9, "title": "x", "author_id": 1, "price": 1}, {"id": 4, "title": "X", "author_id": 1, "price": 2}, {"id": 5, "title": "ghost", "author_id": 7, "price": 99}]}'
    expected: '[{"id": 1, "name": "A", "books": [{"id": 4, "title": "X"}, {"id": 9, "title": "x"}], "book_count": 2, "total_price": 3}]'
    hidden: true
    weight: 1
  explanation: A nested serializer is a group-by-parent step plus per-child field selection; compute derived fields (count, total) from the grouped list so they cannot disagree with it.
- id_key: d46-router-patch
  type: mcq
  difficulty: beginner
  points: 2
  prompt: A `ModelViewSet` is registered with `router.register('books', BookViewSet)` under `/api/`. Which request partially updates book 7, and what status does a failed validation return by default?
  multiple: false
  options:
  - text: '`PUT /api/books/7/partial/`; 422'
    correct: false
  - text: '`PATCH /api/books/7/`; 400 with a field-error dict'
    correct: true
  - text: '`PATCH /api/books/`; 400 with a field-error dict'
    correct: false
  - text: '`POST /api/books/7/`; 422'
    correct: false
  explanation: 'The router maps PUT (full) and PATCH (partial) to the detail route `/books/{pk}/`. DRF serializer validation errors return 400 Bad Request with `{field: [messages]}`; FastAPI/Pydantic uses 422 instead.'
- id_key: d47-permission-matrix
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 47 — Permission classes and object-level checks.** Implement `decide(request)` as pure logic. Each request is `{"user": null | {"id", "role", "active"}, "method": "GET", "owner_id": int | null}` and the answer is an HTTP status. Rules, checked in order:

    1. `user` is null: `401`.
    2. user is not active: `403`.
    3. method is `GET`, `HEAD` or `OPTIONS`, or the role is `admin`: `200`.
    4. role `editor`: `POST` is `200`; `PUT`, `PATCH`, `DELETE` are `200` only when `owner_id` equals the user's id (the object-level "only owner can edit" rule), else `403`.
    5. every other role (for example `reader`) or unknown role: `403`.

    Print the statuses as a JSON list in input order.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      requests = json.loads(sys.stdin.read())["requests"]


      def decide(r):
          """Return the HTTP status for one request: 200, 401 or 403."""
          return 403


      print(json.dumps([decide(r) for r in requests]))
  test_cases:
  - stdin: '{"requests": [{"user": null, "method": "GET", "owner_id": null}, {"user": {"id": 1, "role": "reader", "active": false}, "method": "GET", "owner_id": null}, {"user": {"id": 1, "role": "reader", "active": true}, "method": "GET", "owner_id": 5}, {"user": {"id": 1, "role": "reader", "active": true}, "method": "POST", "owner_id": null}]}'
    expected: '[401, 403, 200, 403]'
    hidden: false
    weight: 1
  - stdin: '{"requests": [{"user": {"id": 2, "role": "editor", "active": true}, "method": "POST", "owner_id": null}, {"user": {"id": 2, "role": "editor", "active": true}, "method": "PATCH", "owner_id": 2}, {"user": {"id": 2, "role": "editor", "active": true}, "method": "DELETE", "owner_id": 3}, {"user": {"id": 9, "role": "admin", "active": true}, "method": "DELETE", "owner_id": 3}]}'
    expected: '[200, 200, 403, 200]'
    hidden: false
    weight: 1
  - stdin: '{"requests": [{"user": {"id": 3, "role": "editor", "active": true}, "method": "PUT", "owner_id": null}, {"user": {"id": 4, "role": "guest", "active": true}, "method": "OPTIONS", "owner_id": null}, {"user": {"id": 4, "role": "guest", "active": true}, "method": "DELETE", "owner_id": 4}, {"user": {"id": 9, "role": "admin", "active": false}, "method": "DELETE", "owner_id": 4}]}'
    expected: '[403, 200, 403, 403]'
    hidden: true
    weight: 1
  explanation: Authentication failures are 401, authorization failures 403. The object-level rule only matters for unsafe methods on an existing object, so create (POST) has no owner to compare.
- id_key: d47-jwt-verify
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 47 — Verify an HS256 JWT.** Implement `verify(token, secret, now)` with the standard library only. A token is `base64url(header).base64url(payload).base64url(signature)` without `=` padding, where the signature is `HMAC-SHA256(secret, "<header>.<payload>")` over the first two encoded segments exactly as received. Checks in this order, first failure wins:

    1. not exactly three dot-separated parts, or header/payload/signature not decodable to JSON objects / bytes: `malformed`
    2. header `alg` is not `HS256`: `invalid` (reject `none`)
    3. signature mismatch (use a constant-time compare): `invalid`
    4. payload has `exp` and `now >= exp`: `expired`
    5. payload has no `sub`: `invalid`
    6. otherwise `ok:<sub>`

    Input: `{"secret", "now", "tokens": [...]}`. Print one result per line.
  languages:
  - python
  starter_code:
    python: |
      import base64
      import hashlib
      import hmac
      import json
      import sys

      d = json.loads(sys.stdin.read())


      def verify(token, secret, now):
          """Return malformed, invalid, expired or ok:<sub>."""
          return "invalid"


      for t in d["tokens"]:
          print(verify(t, d["secret"], d["now"]))
  test_cases:
  - stdin: '{"secret": "s3cret", "now": 1000, "tokens": ["eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhbGljZSIsImV4cCI6MjAwMH0.P83YLhnS1VE_V9ob9iUWn1l-NwvwGvyKaWE-7o3DbRM", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJib2IiLCJleHAiOjkwMH0.GvHVlKCZsBlD1zgRwxHEIXyZqoCv6yGuAL96GmKjd_k", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJldmUifQ.LURNC4S2yF-UizgRo5RrbEiUnj_ricT24NuJZvtPN4M", "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiJjeSIsImV4cCI6NTAwMH0.ASesCyuLQVgNbO3ZKlsvf1tdhmwzlMxjm5KtdxZSvVY", "abc.def", "!!!.@@@.###", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjUwMDB9.0AYVZ1Oga_1FZKDc9xYDvhOtdCoIO7vPO4hVaKi40mQ", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOjd9.PGgQt7q6X6s2lO4I6DrJMSkCtxisroUBLoec901x-0k"]}'
    expected: |-
      ok:alice
      expired
      invalid
      invalid
      malformed
      malformed
      invalid
      ok:7
    hidden: false
    weight: 1
  - stdin: '{"secret": "s3cret", "now": 1000, "tokens": ["eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhZG1pbiIsImV4cCI6MjAwMH0.P83YLhnS1VE_V9ob9iUWn1l-NwvwGvyKaWE-7o3DbRM", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ4IiwiZXhwIjoxMDAwfQ.0Uchy-GmdUP3BbmgrrWJgOZ6MR5hSRrBZA16A_HRq3U", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ4IiwiZXhwIjoxMDAxfQ.0X5Y4dV3UO6rJX_08wverpz9D6QdcVTVJxgekHOvhFc"]}'
    expected: |-
      invalid
      expired
      ok:x
    hidden: true
    weight: 1
  - stdin: '{"secret": "s3cret", "now": 3000, "tokens": ["eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhbGljZSIsImV4cCI6MjAwMH0.P83YLhnS1VE_V9ob9iUWn1l-NwvwGvyKaWE-7o3DbRM"]}'
    expected: expired
    hidden: true
    weight: 1
  explanation: Verify the signature before trusting any claim, pin the algorithm, and compare in constant time. Expiry is checked against an injected clock so the function stays testable.
- id_key: d47-jwt-refresh
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: Why do APIs issue a short-lived access token together with a longer-lived refresh token instead of one long-lived JWT?
  multiple: false
  options:
  - text: Short tokens are smaller, so requests are faster.
    correct: false
  - text: A stateless JWT cannot be revoked before it expires, so a short life limits what a leaked token can do, while the refresh token can be rotated or revoked server-side.
    correct: true
  - text: Refresh tokens are required by the HS256 algorithm.
    correct: false
  - text: It lets the client skip signature verification on most requests.
    correct: false
  explanation: Stateless verification means the server cannot recall an already issued access token. Keeping it short bounds the damage, and the refresh token is stored or tracked server-side so a session can still be revoked.
- id_key: d48-timing-middleware
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 48 — Request-timing middleware.** Input: `{"clock": [floats], "slow_ms": int, "requests": [{"path", "status"}]}`. The injected clock yields the next value on every call. Write a `timing` middleware that wraps a handler: it calls the clock once before the handler and once after, and the elapsed time in milliseconds is `round((after - before) * 1000)`. For every request print `<path> <status> <ms>ms`, followed by ` SLOW` when `ms >= slow_ms`. The clock must be called exactly twice per request.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())
      ticks = iter(d["clock"])


      def clock():
          return next(ticks)  # injected clock: each call consumes the next tick


      def timing(handler):
          """Wrap handler(req) -> status so the result carries the elapsed milliseconds."""
          return handler


      handle = timing(lambda r: r["status"])
      for r in d["requests"]:
          # Print one line per request as described in the prompt.
          pass
  test_cases:
  - stdin: '{"clock": [10.0, 10.05, 11.0, 11.5], "slow_ms": 100, "requests": [{"path": "/a", "status": 200}, {"path": "/b", "status": 500}]}'
    expected: |-
      /a 200 50ms
      /b 500 500ms SLOW
    hidden: false
    weight: 1
  - stdin: '{"clock": [0.0, 0.0], "slow_ms": 1, "requests": [{"path": "/", "status": 204}]}'
    expected: / 204 0ms
    hidden: true
    weight: 1
  - stdin: '{"clock": [1.0, 1.125, 2.0, 2.25, 5.0, 5.0625], "slow_ms": 200, "requests": [{"path": "/x", "status": 200}, {"path": "/y", "status": 404}, {"path": "/z", "status": 200}]}'
    expected: |-
      /x 200 125ms
      /y 404 250ms SLOW
      /z 200 62ms
    hidden: true
    weight: 1
  explanation: Injecting the clock makes timing deterministic. A middleware is just a function that wraps the next callable and does work before and after it.
- id_key: d48-middleware-chain
  type: coding
  difficulty: advanced
  points: 5
  prompt: '**Day 48 — Middleware order.** Input: `{"middlewares": [names, outermost first], "path": "/x"}`. Build the chain around `view` (which logs `view` and returns status 200). Every middleware named `M` logs `M:in` before calling the next layer and `M:out` after it returns, then passes the status through. Special case: the middleware named `auth`, for a path starting with `/private`, logs `auth:in` then `auth:deny` and returns `401` without calling the next layer (so there is no `auth:out`). Print `{"status": ..., "log": [...]}` with `json.dumps` defaults.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())
      log = []


      def view(path):
          log.append("view")
          return 200


      def build(middlewares, view):
          """Wrap view with the middlewares; the first name in the list is the outermost layer."""
          return view


      status = build(d["middlewares"], view)(d["path"])
      print(json.dumps({"status": status, "log": log}))
  test_cases:
  - stdin: '{"middlewares": ["log", "timing"], "path": "/x"}'
    expected: '{"status": 200, "log": ["log:in", "timing:in", "view", "timing:out", "log:out"]}'
    hidden: false
    weight: 1
  - stdin: '{"middlewares": ["log", "auth", "timing"], "path": "/private/1"}'
    expected: '{"status": 401, "log": ["log:in", "auth:in", "auth:deny", "log:out"]}'
    hidden: false
    weight: 1
  - stdin: '{"middlewares": ["auth", "log"], "path": "/public"}'
    expected: '{"status": 200, "log": ["auth:in", "log:in", "view", "log:out", "auth:out"]}'
    hidden: true
    weight: 1
  - stdin: '{"middlewares": [], "path": "/private"}'
    expected: '{"status": 200, "log": ["view"]}'
    hidden: true
    weight: 1
  - stdin: '{"middlewares": ["timing", "log", "auth"], "path": "/private/9"}'
    expected: '{"status": 401, "log": ["timing:in", "log:in", "auth:in", "auth:deny", "log:out", "timing:out"]}'
    hidden: true
    weight: 1
  explanation: Requests travel inward through the list order and responses unwind in reverse. A middleware that short-circuits (auth) stops the inner layers, but outer layers still see the response.
- id_key: d48-signal-dispatcher
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 48 — Signal dispatcher.** Implement Django-style signals. Commands arrive one per line: `connect <signal> <receiver> [sender]`, `disconnect <signal> <receiver> [sender]` and `send <signal> [sender]`.

    - A receiver is identified by `(signal, receiver, sender)`; connecting the same triple twice keeps one copy; disconnecting a missing triple does nothing.
    - `send` calls matching receivers in connection order. A receiver with no sender filter matches every send; one with a sender filter matches only a send with that same sender.
    - Calling receiver `r` produces the string `r`, except that names beginning with `bad` raise, and the dispatcher (like `send_robust`) records `r:error` and still calls the remaining receivers.
    - For every `send` print the JSON list of results (`[]` if none). The other commands print nothing.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      # Commands, one per line:
      #   connect <signal> <receiver> [sender]     disconnect <signal> <receiver> [sender]     send <signal> [sender]
      registry = []
      for line in sys.stdin.read().splitlines():
          parts = line.split()
          if not parts:
              continue
          # Update the registry; for "send" print the JSON list of results.
  test_cases:
  - stdin: |
      connect post_save audit
      connect post_save notify User
      connect post_save audit
      send post_save User
      send post_save Book
      send pre_save User
    expected: |-
      ["audit", "notify"]
      ["audit"]
      []
    hidden: false
    weight: 1
  - stdin: |
      connect post_save bad_hook
      connect post_save audit
      send post_save
      disconnect post_save bad_hook
      send post_save
    expected: |-
      ["bad_hook:error", "audit"]
      ["audit"]
    hidden: true
    weight: 1
  - stdin: |
      connect s a X
      connect s b
      connect s c X
      disconnect s b
      disconnect s zzz
      send s X
      send s Y
    expected: |-
      ["a", "c"]
      []
    hidden: true
    weight: 1
  explanation: A signal registry is an ordered, de-duplicated list of receivers with optional sender filtering. Robust sending isolates a failing receiver so one bug cannot break the rest.
- id_key: d48-cleanup-command
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 48 — Management command: cleanup.** Simulate `manage.py cleanup_sessions --days N [--dry-run]`. Input: `{"today": "YYYY-MM-DD", "days": N, "dry_run": bool, "sessions": [{"id", "last_seen": "YYYY-MM-DD"}]}`. A session is stale when `last_seen` is strictly before `today - N days` (a session exactly N days old is kept). Print `Deleted K sessions` (or `Would delete K sessions` in dry-run mode), then on a second line the JSON list of session ids that remain afterwards, in input order. A dry run changes nothing, so every id remains.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())

      # Print the summary line, then the JSON list of session ids that remain.
  test_cases:
  - stdin: '{"today": "2024-03-10", "days": 30, "dry_run": false, "sessions": [{"id": 1, "last_seen": "2024-01-01"}, {"id": 2, "last_seen": "2024-02-09"}, {"id": 3, "last_seen": "2024-02-08"}, {"id": 4, "last_seen": "2024-03-10"}]}'
    expected: |-
      Deleted 2 sessions
      [2, 4]
    hidden: false
    weight: 1
  - stdin: '{"today": "2024-03-10", "days": 30, "dry_run": true, "sessions": [{"id": 1, "last_seen": "2023-12-31"}, {"id": 2, "last_seen": "2024-03-01"}]}'
    expected: |-
      Would delete 1 sessions
      [1, 2]
    hidden: true
    weight: 1
  - stdin: '{"today": "2024-03-01", "days": 1, "dry_run": false, "sessions": []}'
    expected: |-
      Deleted 0 sessions
      []
    hidden: true
    weight: 1
  explanation: Management commands should be idempotent and offer a dry run. Compute the cutoff once and compare dates, not strings of mixed formats.
- id_key: d48-middleware-order
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: '`MIDDLEWARE = [A, B, C]` in Django. In what order do the layers see the request and the response?'
  multiple: false
  options:
  - text: Request A, B, C then view; response C, B, A.
    correct: true
  - text: Request C, B, A then view; response A, B, C.
    correct: false
  - text: Request A, B, C then view; response A, B, C.
    correct: false
  - text: Order is undefined, Django runs them in parallel.
    correct: false
  explanation: 'The list is an onion: the request passes top to bottom, the view runs in the centre and the response unwinds bottom to top. This is why SessionMiddleware must precede AuthenticationMiddleware.'
- id_key: d49-base62
  type: coding
  difficulty: beginner
  points: 3
  prompt: '**Day 49 (revision) — Base62 codec for a URL shortener.** The alphabet is `0-9`, `A-Z`, `a-z` in that order (`0`=0, `A`=10, `a`=36, `z`=61). Read commands, one per line: `enc <non-negative int>` prints the base62 string (`0` encodes to `0`, no leading zeros otherwise); `dec <string>` prints the integer, or `invalid` when the string is empty or contains a character outside the alphabet.'
  languages:
  - python
  starter_code:
    python: |
      import sys

      ALPHABET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"


      def encode(n):
          """Non-negative int -> base62 string (0 -> "0")."""
          return ""


      def decode(s):
          """base62 string -> int, or None if s is empty or has a character outside ALPHABET."""
          return None


      for line in sys.stdin.read().splitlines():
          cmd, _, arg = line.partition(" ")
          # enc <int> prints the code; dec <code> prints the int or the word invalid.
  test_cases:
  - stdin: |
      enc 0
      enc 61
      enc 62
      enc 3844
      dec 100
      dec z
    expected: |-
      0
      z
      10
      100
      3844
      61
    hidden: false
    weight: 1
  - stdin: "enc 125\nenc 9999999\ndec 2Bi\ndec a-b\ndec \n"
    expected: |-
      21
      fxSJ
      8414
      invalid
      invalid
    hidden: true
    weight: 1
  - stdin: |
      enc 238327
      dec zzz
      dec 0
    expected: |-
      zzz
      238327
      0
    hidden: true
    weight: 1
  explanation: Base62 is repeated divmod by 62 read from the last remainder back. Decoding validates every character so user-supplied codes cannot raise.
- id_key: d49-url-shortener
  type: coding
  difficulty: advanced
  points: 6
  prompt: |-
    **Day 49 (revision) — URL shortener core.** Commands arrive one per line and each prints one response line.

    - `SHORTEN <url>`: the url must match `^https?://\S+$`, else `400`. A url already shortened without an alias returns `200 <code>` (same code). Otherwise generate the next code: a counter starting at 3844 (so the first code is `100`) is base62 encoded (alphabet `0-9A-Za-z`); if that code is already taken, including by a custom alias, skip to the next counter value. A new mapping prints `201 <code>`.
    - `SHORTEN <url> <alias>`: same url check; alias must be 3 to 10 alphanumeric characters else `400`; an alias already in use (by any code) is `409`; otherwise store it and print `201 <alias>`. Aliased mappings never count as the url's auto code.
    - `GET <code>`: `302 <url>` when known, else `404`.
  languages:
  - python
  starter_code:
    python: |
      import re
      import sys

      ALPHABET = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

      # SHORTEN <url> [alias]  /  GET <code>, one command per line.
      for line in sys.stdin.read().splitlines():
          parts = line.split()
          if not parts:
              continue
          # Print the response line for every command.
  test_cases:
  - stdin: |
      SHORTEN https://a.dev/x
      SHORTEN https://a.dev/x
      SHORTEN https://b.dev
      GET 100
      GET 101
      GET zzz
    expected: |-
      201 100
      200 100
      201 101
      302 https://a.dev/x
      302 https://b.dev
      404
    hidden: false
    weight: 1
  - stdin: |
      SHORTEN ftp://bad
      SHORTEN https://a.dev my-link
      SHORTEN https://a.dev ab
      SHORTEN https://a.dev docs
      SHORTEN https://b.dev docs
      GET docs
    expected: |-
      400
      400
      400
      201 docs
      409
      302 https://a.dev
    hidden: true
    weight: 1
  - stdin: |
      SHORTEN https://a.dev 100
      SHORTEN https://a.dev
      SHORTEN https://c.dev
      SHORTEN https://c.dev
      GET 101
      GET 100
    expected: |-
      201 100
      201 101
      201 102
      200 102
      302 https://a.dev
      302 https://a.dev
    hidden: true
    weight: 1
  explanation: Counter plus base62 guarantees unique codes without retries, but custom aliases share the same namespace, so generation must skip occupied codes. Idempotent re-shortening returns 200 with the existing code.
- id_key: d49-counter-vs-hash
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A shortener derives codes from `base62(auto-increment id)` instead of the first 7 characters of a hash of the URL. What is the main advantage?
  multiple: false
  options:
  - text: Counter-based codes are unguessable.
    correct: false
  - text: Codes are unique by construction, whereas truncated hashes can collide and need retry logic.
    correct: true
  - text: Base62 is faster to decode than a hash lookup.
    correct: false
  - text: It removes the need for a database.
    correct: false
  explanation: Distinct integers always encode to distinct base62 strings. The trade-off is that sequential ids are guessable and need a single source of ids (or a range allocator) when scaled out.
---

# Code Comeback: Django and DRF (Days 43 to 49)

Auto-checked parts run as Python programs (stdin to stdout) against the standard library only, so each day's pure core is extracted: schema and constraints as SQLite DDL, ORM queries as SQL, query counting with a trace callback, and permission, middleware and signal logic as plain Python. The framework projects themselves are built locally and must meet the definition of done listed under each day.

## Phase: Django ORM and models (Days 43 to 45)

- **Day 43, models and relations.** Auto-checked: `d43-library-schema` (write the DDL; the checker inserts and deletes rows and compares OK/ERR per statement) and an MCQ on `on_delete`. Build locally: a Django app `library` with `Author`, `Book`, `Member`, `Loan`. Done when `makemigrations --check` is clean, `migrate` runs on an empty database, and `python manage.py test library` passes tests for duplicate ISBN (IntegrityError), `PROTECT` on deleting a member with loans (ProtectedError), the `returned_on >= loaned_on` CheckConstraint, and the conditional UniqueConstraint allowing one open loan per book. All four models are registered in admin.
- **Day 44, ORM queries.** Auto-checked: `d44-orm-filters`, `d44-orm-aggregates`, `d44-orm-values-distinct`, 15 queries in total across filter, Q, F, annotate, aggregate, values, distinct, exclude and slicing, judged by exact JSON rows. Build locally: the same 15 as ORM querysets in `queries.py` with one test each; done when every test passes and `str(qs.query)` for the annotate and F queries shows GROUP BY / the column comparison.
- **Day 45, N+1.** Auto-checked: `d45-fix-n-plus-one` (query count must stay within 2) plus an MCQ on `select_related` versus `prefetch_related`. Build locally: reproduce an N+1 on a book list endpoint, then fix it. Done when `assertNumQueries` fails at 1+N before the fix and passes at 1 (`select_related`) and 2 (`prefetch_related`) after, with the results unchanged.

## Phase: Django REST Framework (Days 46 to 49)

- **Day 46, serializers and viewsets.** Auto-checked: `d46-validate-book` (field errors dict plus object-level error), `d46-nested-serializer` (nested output with derived fields) and an MCQ on routers. Build locally: a Book CRUD API with a `ModelViewSet` on a router. Done when `GET`/`POST /api/books/` return 200/201, `GET`/`PUT`/`PATCH`/`DELETE /api/books/{id}/` return 200/200/200/204, invalid payloads return 400 with a `{field: [messages]}` body, unknown ids return 404, reads nest the author while writes accept `author_id`, and at least 8 `APIClient` tests pass.
- **Day 47, auth and permissions.** Auto-checked: `d47-permission-matrix` (role and owner rules to status codes), `d47-jwt-verify` (HS256 verification with an injected clock) and an MCQ on refresh tokens. Build locally: JWT login plus an `IsOwnerOrAdmin` permission. Done when `POST /api/token/` returns 200 with access and refresh tokens for valid credentials and 401 otherwise, anonymous writes return 401, a non-owner `PATCH` returns 403, the owner and an admin get 200, and the matching tests pass.
- **Day 48, middleware, signals, commands.** Auto-checked: `d48-timing-middleware`, `d48-middleware-chain`, `d48-signal-dispatcher`, `d48-cleanup-command` and an MCQ on middleware order. Build locally: middleware adding an `X-Response-Time-ms` header, a `post_save` receiver on `Book` that writes an `AuditLog` row, and `manage.py cleanup_sessions --days 30 --dry-run`. Done when tests assert the header is present and numeric, saving a Book creates exactly one audit row, and the command with `--dry-run` deletes nothing while a real run deletes only sessions older than 30 days (checked via `call_command` output).
- **Day 49, revision: URL shortener.** Auto-checked: `d49-base62` (codec), `d49-url-shortener` (collision handling, aliases, redirect lookup) and an MCQ on counter versus hash codes. Build locally: the shortener as a Django app. Done when `POST /api/shorten/` returns 201 (new), 200 (existing url), 400 (bad url) and 409 (alias taken), `GET /{code}` returns 302 with a `Location` header or 404, at least 6 tests pass, and Day 43 is redone from a blank project in under 30 minutes.
