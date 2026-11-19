---
kind: quiz
id_key: interview-prep-45/code-comeback/sql
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — SQL
position: 10
estimated_minutes: 240
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 240
questions:
- id_key: d57-high-earners
  type: coding
  difficulty: beginner
  points: 2
  prompt: |-
    **Day 57 — High earners.** Table `employees(id, name, dept_id, manager_id, salary, hire_year, bonus)`. Return `name, salary` for every employee earning at least 120000, highest salary first and ties by name A-Z.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", 200000], ["Bala", 150000], ["Chitra", 150000], ["Esha", 140000], ["Kiran", 130000], ["Dev", 120000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", 200000], ["Bala", 150000], ["Chitra", 150000], ["Lata", 150000], ["Esha", 140000], ["Kiran", 130000], ["Dev", 120000]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Asha", 200000], ["Zed", 175000], ["Bala", 150000], ["Chitra", 150000], ["Esha", 140000], ["Kiran", 130000], ["Dev", 120000]]'
    hidden: true
    weight: 1
  explanation: Plain filter plus a two-key sort. Always add the tie-breaker; without it two equal salaries can come back in either order.
- id_key: d57-null-bonus
  type: coding
  difficulty: beginner
  points: 2
  prompt: |-
    **Day 57 — Missing bonus.** Return `id, name` of employees whose `bonus` is unknown (NULL), ordered by id. Note that a bonus of 0 is a known value and must NOT be returned.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[2, "Bala"], [4, "Dev"], [6, "Farid"], [8, "Hari"], [9, "Indu"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[[2, "Bala"], [4, "Dev"], [6, "Farid"], [8, "Hari"], [9, "Indu"], [12, "Lata"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[[2, "Bala"], [4, "Dev"], [6, "Farid"], [8, "Hari"], [9, "Indu"], [12, "Zed"]]'
    hidden: true
    weight: 1
  explanation: '`bonus = NULL` is never true because NULL compares as unknown; use `IS NULL`. Jay has bonus 0, which is not NULL.'
- id_key: d57-total-comp
  type: coding
  difficulty: beginner
  points: 2
  prompt: |-
    **Day 57 — Total compensation.** Return `name, total` where total is salary plus bonus, treating a missing bonus as 0. Order by total descending then name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", 220000], ["Esha", 170000], ["Chitra", 160000], ["Bala", 150000], ["Kiran", 145000], ["Dev", 120000], ["Jay", 110000], ["Gita", 105000], ["Farid", 100000], ["Hari", 90000], ["Indu", 80000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", 220000], ["Esha", 170000], ["Chitra", 160000], ["Bala", 150000], ["Lata", 150000], ["Kiran", 145000], ["Dev", 120000], ["Jay", 110000], ["Gita", 105000], ["Farid", 100000], ["Mohan", 96000], ["Hari", 90000], ["Indu", 80000]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Asha", 220000], ["Zed", 175000], ["Esha", 170000], ["Chitra", 160000], ["Bala", 150000], ["Kiran", 145000], ["Dev", 120000], ["Jay", 110000], ["Gita", 105000], ["Farid", 100000], ["Hari", 90000], ["Indu", 80000]]'
    hidden: true
    weight: 1
  explanation: '`salary + NULL` is NULL, so rows would silently lose their total. `COALESCE(bonus, 0)` supplies the default.'
- id_key: d57-not-pune
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 57 — Not in Pune.** Table `customers(id, name, city)`. Return `id, name` of customers who do not live in Pune. Customers whose city is unknown (NULL) do not live in Pune either, so they must be included. Order by id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT);
      INSERT INTO customers VALUES (1,'Ana','Pune'),(2,'Ben','Delhi'),(3,'Cara',NULL),(4,'Dan','Pune'),(5,'Eli','Mumbai'),(6,'Fay','Delhi');
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[2, "Ben"], [3, "Cara"], [5, "Eli"], [6, "Fay"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO customers VALUES (7,'Gus',NULL),(8,'Hana','Pune');
    expected: '[[2, "Ben"], [3, "Cara"], [5, "Eli"], [6, "Fay"], [7, "Gus"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO customers VALUES (7,'Gus','pune');
    expected: '[[2, "Ben"], [3, "Cara"], [5, "Eli"], [6, "Fay"], [7, "Gus"]]'
    hidden: true
    weight: 1
  explanation: '`city <> ''Pune''` is unknown (not true) when city is NULL, so the row is dropped unless you add `OR city IS NULL`. In SQLite string comparison is case-sensitive, so ''pune'' is a different city.'
- id_key: d57-not-a-manager
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 57 — Employees who manage nobody.** Return `id, name` of employees who are not the manager of anyone (nobody has their id in `manager_id`). The `manager_id` column contains NULL for the top boss, which breaks the obvious `NOT IN` version. Order by id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[3, "Chitra"], [4, "Dev"], [6, "Farid"], [7, "Gita"], [9, "Indu"], [10, "Jay"], [11, "Kiran"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[[3, "Chitra"], [4, "Dev"], [6, "Farid"], [7, "Gita"], [9, "Indu"], [10, "Jay"], [11, "Kiran"], [12, "Lata"], [13, "Mohan"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[[3, "Chitra"], [4, "Dev"], [6, "Farid"], [7, "Gita"], [10, "Jay"], [11, "Kiran"], [12, "Zed"]]'
    hidden: true
    weight: 1
  explanation: '`x NOT IN (list containing NULL)` evaluates to unknown for every x, so it returns no rows at all. `NOT EXISTS` (or `NOT IN` over a list filtered with `WHERE manager_id IS NOT NULL`) is NULL-safe.'
- id_key: d57-bonus-nulls-last
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 57 — Bonus ranking, unknowns last.** Return `name, bonus` ordered by bonus descending with employees that have no bonus (NULL) listed last; break ties by name. Use a dialect-neutral technique (a boolean sort key), not `NULLS LAST`.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Esha", 30000], ["Asha", 20000], ["Kiran", 15000], ["Chitra", 10000], ["Gita", 5000], ["Jay", 0], ["Bala", null], ["Dev", null], ["Farid", null], ["Hari", null], ["Indu", null]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Esha", 30000], ["Asha", 20000], ["Kiran", 15000], ["Chitra", 10000], ["Gita", 5000], ["Mohan", 1000], ["Jay", 0], ["Bala", null], ["Dev", null], ["Farid", null], ["Hari", null], ["Indu", null], ["Lata", null]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Esha", 30000], ["Asha", 20000], ["Kiran", 15000], ["Chitra", 10000], ["Gita", 5000], ["Jay", 0], ["Bala", null], ["Dev", null], ["Farid", null], ["Hari", null], ["Indu", null], ["Zed", null]]'
    hidden: true
    weight: 1
  explanation: SQLite sorts NULL first in ascending order and last in descending order, PostgreSQL the opposite. Sorting by `(bonus IS NULL)` first makes the behaviour explicit everywhere (SQLite 3.30+ and PostgreSQL also accept `NULLS LAST`).
- id_key: d57-paid-page
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 57 — Pagination of paid orders.** Table `orders(id, customer_id, amount, status, order_date, coupon)`. Return `id, amount` of orders with status 'paid', biggest amount first (ties by id). Return page N (1-based) with 3 rows per page, N supplied as the placeholder.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. The statement takes one `?` placeholder, bound to the first line of standard input. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      first, _, extra = sys.stdin.read().partition("\n")
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(extra)  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY, (int(first),)).fetchall()]))
  test_cases:
  - stdin: |
      1
    expected: '[[6, 900], [9, 600], [1, 500]]'
    hidden: false
    weight: 1
  - stdin: |-
      1
      INSERT INTO orders VALUES (11,1,1000,'paid','2024-04-01',NULL);
    expected: '[[11, 1000], [6, 900], [9, 600]]'
    hidden: true
    weight: 1
  - stdin: |
      3
    expected: '[[5, 150], [10, 100]]'
    hidden: true
    weight: 1
  explanation: LIMIT/OFFSET paging needs a stable total order, which is why the id tie-breaker matters. For deep pages keyset pagination (`WHERE (amount, id) < (?, ?)`) avoids scanning the skipped rows.
- id_key: d58-inner-join-dept
  type: coding
  difficulty: beginner
  points: 2
  prompt: |-
    **Day 58 — Employees with department names.** Return `employee, department` (employee name and department name) for every employee that belongs to a department. Employees without a department are excluded. Order by employee name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO departments VALUES (1,'Engineering'),(2,'Sales'),(3,'HR'),(4,'Legal');
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", "Engineering"], ["Bala", "Engineering"], ["Chitra", "Engineering"], ["Dev", "Engineering"], ["Esha", "Sales"], ["Farid", "Sales"], ["Gita", "Sales"], ["Hari", "HR"], ["Indu", "HR"], ["Kiran", "Sales"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", "Engineering"], ["Bala", "Engineering"], ["Chitra", "Engineering"], ["Dev", "Engineering"], ["Esha", "Sales"], ["Farid", "Sales"], ["Gita", "Sales"], ["Hari", "HR"], ["Indu", "HR"], ["Kiran", "Sales"], ["Lata", "Engineering"], ["Mohan", "Legal"]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
      INSERT INTO departments VALUES (5,'Ops');
    expected: '[["Asha", "Engineering"], ["Bala", "Engineering"], ["Chitra", "Engineering"], ["Dev", "Engineering"], ["Esha", "Sales"], ["Farid", "Sales"], ["Gita", "Sales"], ["Hari", "HR"], ["Indu", "HR"], ["Kiran", "Sales"], ["Zed", "HR"]]'
    hidden: true
    weight: 1
  explanation: An INNER JOIN keeps only matching pairs, so Jay (dept_id NULL) disappears.
- id_key: d58-dept-headcount
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 58 — Headcount per department, including empty ones.** Return `department, headcount` for EVERY department, including departments with zero employees (headcount 0). Order by department name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO departments VALUES (1,'Engineering'),(2,'Sales'),(3,'HR'),(4,'Legal');
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Engineering", 4], ["HR", 2], ["Legal", 0], ["Sales", 4]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Engineering", 5], ["HR", 2], ["Legal", 1], ["Sales", 4]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
      INSERT INTO departments VALUES (5,'Ops');
    expected: '[["Engineering", 4], ["HR", 3], ["Legal", 0], ["Ops", 0], ["Sales", 4]]'
    hidden: true
    weight: 1
  explanation: Start from departments and LEFT JOIN employees. `COUNT(e.id)` ignores the NULLs made by the missing match, while `COUNT(*)` would report 1 for an empty department.
- id_key: d58-employee-manager
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 58 — Employee and manager.** Return `employee, manager` where manager is the manager's name, or the text 'none' for the person with no manager. Include every employee. Order by employee id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", "none"], ["Bala", "Asha"], ["Chitra", "Asha"], ["Dev", "Bala"], ["Esha", "Asha"], ["Farid", "Esha"], ["Gita", "Esha"], ["Hari", "Asha"], ["Indu", "Hari"], ["Jay", "Asha"], ["Kiran", "Esha"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", "none"], ["Bala", "Asha"], ["Chitra", "Asha"], ["Dev", "Bala"], ["Esha", "Asha"], ["Farid", "Esha"], ["Gita", "Esha"], ["Hari", "Asha"], ["Indu", "Hari"], ["Jay", "Asha"], ["Kiran", "Esha"], ["Lata", "Bala"], ["Mohan", "none"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Asha", "none"], ["Bala", "Asha"], ["Chitra", "Asha"], ["Dev", "Bala"], ["Esha", "Asha"], ["Farid", "Esha"], ["Gita", "Esha"], ["Hari", "Asha"], ["Indu", "Hari"], ["Jay", "Asha"], ["Kiran", "Esha"], ["Zed", "Indu"]]'
    hidden: true
    weight: 1
  explanation: A self-join uses the same table twice under two aliases. It has to be a LEFT JOIN or the top boss is lost.
- id_key: d58-earns-more-than-manager
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 58 — Earns more than their manager.** Return `name` of employees whose salary is strictly greater than their manager's salary. Order by name. (The seed has nobody; hidden tests add people who do.)

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Nila',3,9,95000,2024,NULL),(13,'Omar',3,9,70000,2024,NULL);
    expected: '[["Nila"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Pia',1,4,500000,2024,NULL);
    expected: '[["Pia"]]'
    hidden: true
    weight: 1
  explanation: Join the table to itself on `m.id = e.manager_id`, then compare columns from the two aliases. The inner join also removes the top boss, which has no manager to compare to.
- id_key: d58-customers-without-orders
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 58 — Anti-join: customers with no orders.** Return `id, name` of customers who have never placed an order. Be careful: `orders.customer_id` contains NULL (guest checkouts), so the naive `NOT IN (SELECT customer_id FROM orders)` returns nothing. Order by id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT);
      INSERT INTO customers VALUES (1,'Ana','Pune'),(2,'Ben','Delhi'),(3,'Cara',NULL),(4,'Dan','Pune'),(5,'Eli','Mumbai'),(6,'Fay','Delhi');
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[6, "Fay"]]'
    hidden: false
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Pune'),(8,'Hana',NULL);
      INSERT INTO orders VALUES (11,7,800,'paid','2024-04-01',NULL),(12,NULL,50,'paid','2024-04-02',NULL);
    expected: '[[6, "Fay"], [8, "Hana"]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Chennai');
      INSERT INTO orders VALUES (11,6,120,'paid','2024-04-03',NULL),(12,7,999,'refunded','2024-04-04','SAVE10');
    expected: '[]'
    hidden: true
    weight: 1
  explanation: The anti-join pattern is LEFT JOIN plus `WHERE right.pk IS NULL` (NOT EXISTS is equivalent). It is immune to NULLs in the foreign-key column, unlike NOT IN.
- id_key: d59-nth-highest-salary
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 59 — Nth highest salary.** Return exactly one row with one column: the Nth highest DISTINCT salary in `employees`, or NULL when there are fewer than N distinct salaries. N comes from the placeholder (1-based).

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. The statement takes one `?` placeholder, bound to the first line of standard input. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      first, _, extra = sys.stdin.read().partition("\n")
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(extra)  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY, (int(first),)).fetchall()]))
  test_cases:
  - stdin: |
      1
    expected: '[[200000]]'
    hidden: false
    weight: 1
  - stdin: |
      3
    expected: '[[140000]]'
    hidden: true
    weight: 1
  - stdin: |-
      3
      INSERT INTO employees VALUES (12,'Q',1,1,300000,2024,NULL);
    expected: '[[150000]]'
    hidden: true
    weight: 1
  - stdin: |
      8
    expected: '[[90000]]'
    hidden: true
    weight: 1
  - stdin: |
      50
    expected: '[[null]]'
    hidden: true
    weight: 1
  explanation: Wrapping the LIMIT/OFFSET query in an outer SELECT turns an empty result into a single NULL row. Distinct matters because two people earn 150000. `DENSE_RANK() = N` is the window-function version (Day 61).
- id_key: d59-dept-stats
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 59 — Department statistics.** Return `department, headcount, avg_salary, max_salary` for each department that has at least 2 employees. avg_salary is the average salary rounded to the nearest integer (use `CAST(ROUND(AVG(salary)) AS INTEGER)`). Order by department name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO departments VALUES (1,'Engineering'),(2,'Sales'),(3,'HR'),(4,'Legal');
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Engineering", 4, 155000, 200000], ["HR", 2, 85000, 90000], ["Sales", 4, 117500, 140000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Engineering", 5, 154000, 200000], ["HR", 2, 85000, 90000], ["Sales", 4, 117500, 140000]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
      INSERT INTO departments VALUES (5,'Ops');
    expected: '[["Engineering", 4, 155000, 200000], ["HR", 3, 115000, 175000], ["Sales", 4, 117500, 140000]]'
    hidden: true
    weight: 1
  explanation: WHERE filters rows before grouping, HAVING filters groups after aggregation, so a condition on COUNT(*) must go in HAVING.
- id_key: d59-duplicate-emails
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 59 — Duplicate subscribers.** Table `subscribers(id, email)`. E-mail addresses are case-insensitive. Return `email, copies` where email is the lower-cased address and copies how many rows share it, only for addresses that appear more than once. Order by email.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE subscribers (id INTEGER PRIMARY KEY, email TEXT NOT NULL);
      INSERT INTO subscribers VALUES (1,'a@x.com'),(2,'B@x.com'),(3,'A@X.com'),(4,'c@x.com'),(5,'b@x.com'),(6,'b@X.com'),(7,'d@x.com');
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["a@x.com", 2], ["b@x.com", 3]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO subscribers VALUES (8,'D@X.com'),(9,'e@x.com');
    expected: '[["a@x.com", 2], ["b@x.com", 3], ["d@x.com", 2]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO subscribers VALUES (8,'c@X.COM'),(9,'C@x.com');
    expected: '[["a@x.com", 2], ["b@x.com", 3], ["c@x.com", 3]]'
    hidden: true
    weight: 1
  explanation: Group by the normalised expression, not the raw column, then keep groups with HAVING COUNT(*) > 1.
- id_key: d59-monthly-revenue
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 59 — Monthly paid revenue.** From `orders`, consider only status 'paid'. Return `month, total, order_count` where month is the first 7 characters of order_date (like 2024-02), only for months with total at least 500. Order by month.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["2024-01", 800, 2], ["2024-03", 1850, 4]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,300,'paid','2024-02-28',NULL);
    expected: '[["2024-01", 800, 2], ["2024-02", 650, 3], ["2024-03", 1850, 4]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,5000,'refunded','2024-02-28',NULL),(12,2,50,'paid','2024-05-01',NULL);
    expected: '[["2024-01", 800, 2], ["2024-03", 1850, 4]]'
    hidden: true
    weight: 1
  explanation: Filter the status in WHERE (row level) and the month total in HAVING (group level). Dates stored as ISO text sort and slice correctly.
- id_key: d60-above-dept-average
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 60 — Above their department average.** Return `name, salary` of employees who earn strictly more than the average salary of their own department (employees without a department are ignored). Use a correlated subquery or a join to a derived table. Order by name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", 200000], ["Esha", 140000], ["Hari", 90000], ["Kiran", 130000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", 200000], ["Esha", 140000], ["Hari", 90000], ["Kiran", 130000]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Asha", 200000], ["Esha", 140000], ["Kiran", 130000], ["Zed", 175000]]'
    hidden: true
    weight: 1
  explanation: A correlated subquery is re-evaluated per outer row and references the outer alias. Comparing to AVG keeps the exact (float) average, so no rounding bias.
- id_key: d60-big-spenders-cte
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 60 — Rewrite with a CTE: big spenders.** A customer's total is the sum of their 'paid' orders. Return `name, total` of customers whose total is strictly greater than the average of all customer totals (customers with no paid orders are not counted in the average). Structure it with a `WITH` CTE that computes totals once and reuse it twice. Order by total descending, then name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT);
      INSERT INTO customers VALUES (1,'Ana','Pune'),(2,'Ben','Delhi'),(3,'Cara',NULL),(4,'Dan','Pune'),(5,'Eli','Mumbai'),(6,'Fay','Delhi');
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      if 'WITH' not in QUERY.upper():
          sys.exit("QUERY must use WITH")
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Ana", 1700], ["Ben", 800]]'
    hidden: false
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Pune'),(8,'Hana',NULL);
      INSERT INTO orders VALUES (11,7,800,'paid','2024-04-01',NULL),(12,NULL,50,'paid','2024-04-02',NULL);
    expected: '[["Ana", 1700], ["Ben", 800], ["Gus", 800]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Chennai');
      INSERT INTO orders VALUES (11,6,120,'paid','2024-04-03',NULL),(12,7,999,'refunded','2024-04-04','SAVE10');
    expected: '[["Ana", 1700], ["Ben", 800]]'
    hidden: true
    weight: 1
  explanation: The CTE names the intermediate result so the nested-subquery version no longer repeats the grouping query. The harness only checks that the statement starts a CTE with WITH.
- id_key: d60-has-large-paid-order
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 60 — EXISTS with a condition.** Return `id, name` of customers that have at least one 'paid' order with amount over 400. Use EXISTS so a customer with several such orders appears once. Order by id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT);
      INSERT INTO customers VALUES (1,'Ana','Pune'),(2,'Ben','Delhi'),(3,'Cara',NULL),(4,'Dan','Pune'),(5,'Eli','Mumbai'),(6,'Fay','Delhi');
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, "Ana"], [2, "Ben"]]'
    hidden: false
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Pune'),(8,'Hana',NULL);
      INSERT INTO orders VALUES (11,7,800,'paid','2024-04-01',NULL),(12,NULL,50,'paid','2024-04-02',NULL);
    expected: '[[1, "Ana"], [2, "Ben"], [7, "Gus"]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Chennai');
      INSERT INTO orders VALUES (11,6,120,'paid','2024-04-03',NULL),(12,7,999,'refunded','2024-04-04','SAVE10');
    expected: '[[1, "Ana"], [2, "Ben"]]'
    hidden: true
    weight: 1
  explanation: EXISTS stops at the first match and cannot multiply rows the way a JOIN does. Ana has two qualifying orders and still appears once.
- id_key: d60-org-depth
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 60 — Org chart depth (recursive CTE).** Return `id, name, depth` for every employee, where depth is 0 for the person with no manager and 1 more than the manager's depth for everyone else. Use `WITH RECURSIVE`. Order by depth, then id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, "Asha", 0], [2, "Bala", 1], [3, "Chitra", 1], [5, "Esha", 1], [8, "Hari", 1], [10, "Jay", 1], [4, "Dev", 2], [6, "Farid", 2], [7, "Gita", 2], [9, "Indu", 2], [11, "Kiran", 2]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Ravi',1,4,60000,2024,NULL),(13,'Sita',1,12,50000,2024,NULL);
    expected: '[[1, "Asha", 0], [2, "Bala", 1], [3, "Chitra", 1], [5, "Esha", 1], [8, "Hari", 1], [10, "Jay", 1], [4, "Dev", 2], [6, "Farid", 2], [7, "Gita", 2], [9, "Indu", 2], [11, "Kiran", 2], [12, "Ravi", 3], [13, "Sita", 4]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Tom',NULL,NULL,10,2024,NULL),(13,'Uma',NULL,12,10,2024,NULL);
    expected: '[[1, "Asha", 0], [12, "Tom", 0], [2, "Bala", 1], [3, "Chitra", 1], [5, "Esha", 1], [8, "Hari", 1], [10, "Jay", 1], [13, "Uma", 1], [4, "Dev", 2], [6, "Farid", 2], [7, "Gita", 2], [9, "Indu", 2], [11, "Kiran", 2]]'
    hidden: true
    weight: 1
  explanation: A recursive CTE has an anchor (the roots) and a recursive member joined back to the CTE; recursion stops when no new rows appear. The last hidden case has two roots.
- id_key: d60-org-path
  type: coding
  difficulty: expert
  points: 5
  prompt: |-
    **Day 60 — Org chart reporting path.** Return `id, path` for every employee where path is the chain of names from the top boss down to the employee joined by ' > ' (for example 'Asha > Esha > Farid'; the top boss's path is just 'Asha'). Order by id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, "Asha"], [2, "Asha > Bala"], [3, "Asha > Chitra"], [4, "Asha > Bala > Dev"], [5, "Asha > Esha"], [6, "Asha > Esha > Farid"], [7, "Asha > Esha > Gita"], [8, "Asha > Hari"], [9, "Asha > Hari > Indu"], [10, "Asha > Jay"], [11, "Asha > Esha > Kiran"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Ravi',1,4,60000,2024,NULL),(13,'Sita',1,12,50000,2024,NULL);
    expected: '[[1, "Asha"], [2, "Asha > Bala"], [3, "Asha > Chitra"], [4, "Asha > Bala > Dev"], [5, "Asha > Esha"], [6, "Asha > Esha > Farid"], [7, "Asha > Esha > Gita"], [8, "Asha > Hari"], [9, "Asha > Hari > Indu"], [10, "Asha > Jay"], [11, "Asha > Esha > Kiran"], [12, "Asha > Bala > Dev > Ravi"], [13, "Asha > Bala > Dev > Ravi > Sita"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Tom',NULL,NULL,10,2024,NULL);
    expected: '[[1, "Asha"], [2, "Asha > Bala"], [3, "Asha > Chitra"], [4, "Asha > Bala > Dev"], [5, "Asha > Esha"], [6, "Asha > Esha > Farid"], [7, "Asha > Esha > Gita"], [8, "Asha > Hari"], [9, "Asha > Hari > Indu"], [10, "Asha > Jay"], [11, "Asha > Esha > Kiran"], [12, "Tom"]]'
    hidden: true
    weight: 1
  explanation: Carry an accumulator column through the recursion and append at each level. `||` is the standard concatenation operator (also valid in PostgreSQL; MySQL needs CONCAT).
- id_key: d61-latest-order-per-customer
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 61 — Latest order per customer.** Return `customer_id, order_id, amount` of each customer's most recent order (latest order_date; ties broken by the larger id). Ignore guest orders with a NULL customer_id. Use ROW_NUMBER(). Order by customer_id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, 6, 900], [2, 9, 600], [3, 5, 150], [4, 7, 400], [5, 8, 250]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,10,'paid','2024-03-01',NULL),(12,4,77,'paid','2024-04-01',NULL);
    expected: '[[1, 11, 10], [2, 9, 600], [3, 5, 150], [4, 12, 77], [5, 8, 250]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,2,10,'paid','2024-03-15',NULL);
    expected: '[[1, 6, 900], [2, 11, 10], [3, 5, 150], [4, 7, 400], [5, 8, 250]]'
    hidden: true
    weight: 1
  explanation: ROW_NUMBER numbers rows inside each partition so rn = 1 is the newest. The window function cannot be filtered in WHERE, hence the subquery.
- id_key: d61-rank-vs-dense-rank
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 61 — RANK vs DENSE_RANK.** Return `name, salary, rnk, drnk` for all employees where rnk is RANK() and drnk is DENSE_RANK() over salary descending. Order by salary descending, then name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", 200000, 1, 1], ["Bala", 150000, 2, 2], ["Chitra", 150000, 2, 2], ["Esha", 140000, 4, 3], ["Kiran", 130000, 5, 4], ["Dev", 120000, 6, 5], ["Jay", 110000, 7, 6], ["Farid", 100000, 8, 7], ["Gita", 100000, 8, 7], ["Hari", 90000, 10, 8], ["Indu", 80000, 11, 9]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", 200000, 1, 1], ["Bala", 150000, 2, 2], ["Chitra", 150000, 2, 2], ["Lata", 150000, 2, 2], ["Esha", 140000, 5, 3], ["Kiran", 130000, 6, 4], ["Dev", 120000, 7, 5], ["Jay", 110000, 8, 6], ["Farid", 100000, 9, 7], ["Gita", 100000, 9, 7], ["Mohan", 95000, 11, 8], ["Hari", 90000, 12, 9], ["Indu", 80000, 13, 10]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Asha", 200000, 1, 1], ["Zed", 175000, 2, 2], ["Bala", 150000, 3, 3], ["Chitra", 150000, 3, 3], ["Esha", 140000, 5, 4], ["Kiran", 130000, 6, 5], ["Dev", 120000, 7, 6], ["Jay", 110000, 8, 7], ["Farid", 100000, 9, 8], ["Gita", 100000, 9, 8], ["Hari", 90000, 11, 9], ["Indu", 80000, 12, 10]]'
    hidden: true
    weight: 1
  explanation: Both give tied rows the same number; RANK leaves gaps afterwards (1,1,3) while DENSE_RANK does not (1,1,2).
- id_key: d61-next-hire
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 61 — Who was hired next (LEAD).** Order employees by hire_year then id. Return `name, next_hire` where next_hire is the name of the next person in that order, or the text 'none' for the last one. Use LEAD with a default value. Final order: hire_year, id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Asha", "Hari"], ["Hari", "Esha"], ["Esha", "Bala"], ["Bala", "Chitra"], ["Chitra", "Kiran"], ["Kiran", "Farid"], ["Farid", "Jay"], ["Jay", "Dev"], ["Dev", "Gita"], ["Gita", "Indu"], ["Indu", "none"]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Asha", "Hari"], ["Hari", "Esha"], ["Esha", "Bala"], ["Bala", "Chitra"], ["Chitra", "Kiran"], ["Kiran", "Farid"], ["Farid", "Jay"], ["Jay", "Dev"], ["Dev", "Gita"], ["Gita", "Lata"], ["Lata", "Indu"], ["Indu", "Mohan"], ["Mohan", "none"]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
    expected: '[["Zed", "Asha"], ["Asha", "Hari"], ["Hari", "Esha"], ["Esha", "Bala"], ["Bala", "Chitra"], ["Chitra", "Kiran"], ["Kiran", "Farid"], ["Farid", "Jay"], ["Jay", "Dev"], ["Dev", "Gita"], ["Gita", "Indu"], ["Indu", "none"]]'
    hidden: true
    weight: 1
  explanation: LEAD(expr, offset, default) looks forward; LAG looks backward. The third argument avoids a NULL on the edge row.
- id_key: d61-month-over-month
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 61 — Month-over-month change (LAG).** Compute paid revenue per month (SUM of amount of 'paid' orders grouped by the first 7 characters of order_date). Return `month, total, change` where change is total minus the previous month's total, or 0 for the first month. Order by month.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["2024-01", 800, 0], ["2024-02", 350, -450], ["2024-03", 1850, 1500]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,40,'paid','2024-05-01',NULL);
    expected: '[["2024-01", 800, 0], ["2024-02", 350, -450], ["2024-03", 1850, 1500], ["2024-05", 40, -1810]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,40,'paid','2023-12-01',NULL);
    expected: '[["2023-12", 40, 0], ["2024-01", 800, 760], ["2024-02", 350, -450], ["2024-03", 1850, 1500]]'
    hidden: true
    weight: 1
  explanation: Aggregate first (CTE), then apply the window function over the aggregated rows. LAG's default argument (total itself) yields change 0 for the first month.
- id_key: d61-running-total
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 61 — Running total of paid orders.** For 'paid' orders, return `id, amount, running_total` where running_total is the cumulative sum of amount when the orders are ordered by order_date then id. Final order: order_date, id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, 500, 500], [2, 300, 800], [4, 200, 1000], [5, 150, 1150], [6, 900, 2050], [8, 250, 2300], [9, 600, 2900], [10, 100, 3000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,40,'paid','2024-01-01',NULL);
    expected: '[[11, 40, 40], [1, 500, 540], [2, 300, 840], [4, 200, 1040], [5, 150, 1190], [6, 900, 2090], [8, 250, 2340], [9, 600, 2940], [10, 100, 3040]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,1,40,'paid','2024-03-09',NULL);
    expected: '[[1, 500, 500], [2, 300, 800], [4, 200, 1000], [5, 150, 1150], [6, 900, 2050], [8, 250, 2300], [11, 40, 2340], [9, 600, 2940], [10, 100, 3040]]'
    hidden: true
    weight: 1
  explanation: 'Spell out the ROWS frame: with only ORDER BY the default frame is RANGE, which lumps rows with equal sort keys together (not an issue here because of the id tie-break, but a common bug).'
- id_key: d61-top3-per-department
  type: coding
  difficulty: advanced
  points: 5
  prompt: |-
    **Day 61 — Top 3 earners per department.** For each department (employees without a department are ignored), return `department, name, salary` of its three best-paid employees. Break salary ties by name A-Z so exactly three rows per department appear when it has three or more people. Order by department name, salary descending, then name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO departments VALUES (1,'Engineering'),(2,'Sales'),(3,'HR'),(4,'Legal');
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Engineering", "Asha", 200000], ["Engineering", "Bala", 150000], ["Engineering", "Chitra", 150000], ["HR", "Hari", 90000], ["HR", "Indu", 80000], ["Sales", "Esha", 140000], ["Sales", "Kiran", 130000], ["Sales", "Farid", 100000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Engineering", "Asha", 200000], ["Engineering", "Bala", 150000], ["Engineering", "Chitra", 150000], ["HR", "Hari", 90000], ["HR", "Indu", 80000], ["Legal", "Mohan", 95000], ["Sales", "Esha", 140000], ["Sales", "Kiran", 130000], ["Sales", "Farid", 100000]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Aaron',2,5,140000,2024,NULL),(13,'Bea',2,5,140000,2024,NULL);
    expected: '[["Engineering", "Asha", 200000], ["Engineering", "Bala", 150000], ["Engineering", "Chitra", 150000], ["HR", "Hari", 90000], ["HR", "Indu", 80000], ["Sales", "Aaron", 140000], ["Sales", "Bea", 140000], ["Sales", "Esha", 140000]]'
    hidden: true
    weight: 1
  explanation: Top-N-per-group is PARTITION BY + ROW_NUMBER + filter on the row number. Use DENSE_RANK instead if ties for third place must all be kept.
- id_key: d62-index-equality
  type: coding
  difficulty: intermediate
  points: 3
  prompt: |-
    **Day 62 — Make the lookup a SEARCH.** The query is `SELECT COUNT(*) FROM orders WHERE customer_id = ?`. Create an index so SQLite searches the index instead of scanning the whole table.

    The starter creates an in-memory SQLite `orders(id, customer_id, status, created, amount)` table with 2000 rows. Assign one `CREATE INDEX` statement to `CREATE_INDEX`; the harness runs it, then asks SQLite for `EXPLAIN QUERY PLAN` of the query and prints what the plan does together with the actual result. The first line of standard input is the parameter.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      db = sqlite3.connect(":memory:")
      db.execute("CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER NOT NULL, status TEXT NOT NULL, created INTEGER NOT NULL, amount INTEGER NOT NULL)")
      STATUSES = ["paid", "pending", "refunded"]
      db.executemany(
          "INSERT INTO orders VALUES (?,?,?,?,?)",
          [(i, i % 50, STATUSES[i % 3], 1000 + (i * 7) % 365, i % 97) for i in range(1, 2001)],
      )
      before = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")}

      CREATE_INDEX = """
      -- write ONE CREATE INDEX statement here
      """

      # === harness (do not edit) ===
      param = int(sys.stdin.read().strip())
      db.execute(CREATE_INDEX)
      new = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")} - before
      QUERY = """SELECT COUNT(*) FROM orders WHERE customer_id = ?"""
      plan = " | ".join(r[3] for r in db.execute("EXPLAIN QUERY PLAN " + QUERY, (param,)))
      uses_new = any(n in plan for n in new)
      print(json.dumps({"uses_new_index": uses_new, "count": db.execute(QUERY, (param,)).fetchone()[0]}))
  test_cases:
  - stdin: |
      7
    expected: '{"uses_new_index": true, "count": 40}'
    hidden: false
    weight: 1
  - stdin: |
      0
    expected: '{"uses_new_index": true, "count": 40}'
    hidden: true
    weight: 1
  - stdin: |
      49
    expected: '{"uses_new_index": true, "count": 40}'
    hidden: true
    weight: 1
  explanation: Without the index the plan is `SCAN orders`; with it, `SEARCH orders USING COVERING INDEX ...`. In PostgreSQL you would compare `EXPLAIN ANALYZE` output (Seq Scan vs Index Scan) before and after.
- id_key: d62-index-filter-sort
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 62 — Index for filter plus sort.** The query is `SELECT id FROM orders WHERE customer_id = ? AND status = 'paid' ORDER BY created, id LIMIT 5`. Create ONE index so SQLite uses it for both the filtering and the ordering, meaning the plan contains no `USE TEMP B-TREE FOR ORDER BY` step. The harness prints whether the index is used, whether a temporary sort is needed, and the ids.

    The starter creates an in-memory SQLite `orders(id, customer_id, status, created, amount)` table with 2000 rows. Assign one `CREATE INDEX` statement to `CREATE_INDEX`; the harness runs it, then asks SQLite for `EXPLAIN QUERY PLAN` of the query and prints what the plan does together with the actual result. The first line of standard input is the parameter.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      db = sqlite3.connect(":memory:")
      db.execute("CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER NOT NULL, status TEXT NOT NULL, created INTEGER NOT NULL, amount INTEGER NOT NULL)")
      STATUSES = ["paid", "pending", "refunded"]
      db.executemany(
          "INSERT INTO orders VALUES (?,?,?,?,?)",
          [(i, i % 50, STATUSES[i % 3], 1000 + (i * 7) % 365, i % 97) for i in range(1, 2001)],
      )
      before = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")}

      CREATE_INDEX = """
      -- write ONE CREATE INDEX statement here
      """

      # === harness (do not edit) ===
      param = int(sys.stdin.read().strip())
      db.execute(CREATE_INDEX)
      new = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")} - before
      QUERY = """SELECT id FROM orders WHERE customer_id = ? AND status = 'paid' ORDER BY created, id LIMIT 5"""
      plan = " | ".join(r[3] for r in db.execute("EXPLAIN QUERY PLAN " + QUERY, (param,)))
      uses_new = any(n in plan for n in new)
      print(json.dumps({"uses_new_index": uses_new, "temp_sort": "TEMP B-TREE" in plan, "ids": [r[0] for r in db.execute(QUERY, (param,))]}))
  test_cases:
  - stdin: |
      3
    expected: '{"uses_new_index": true, "temp_sort": false, "ids": [3, 1203, 1053, 903, 753]}'
    hidden: false
    weight: 1
  - stdin: |
      12
    expected: '{"uses_new_index": true, "temp_sort": false, "ids": [162, 1362, 12, 1212, 1062]}'
    hidden: true
    weight: 1
  - stdin: |
      41
    expected: '{"uses_new_index": true, "temp_sort": false, "ids": [891, 741, 1941, 591, 1791]}'
    hidden: true
    weight: 1
  explanation: Equality columns first (customer_id, status), then the sort column (created). Index entries end with the rowid, so the id tie-break is free. Swapping the order, e.g. (created, customer_id, status), makes the equality filters impossible to seek on.
- id_key: d62-covering-index
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 62 — Covering index for an aggregate.** The query is `SELECT status, COUNT(*) FROM orders WHERE customer_id = ? GROUP BY status ORDER BY status`. Create an index that lets SQLite answer it from the index alone (the plan says `COVERING INDEX`) with no temporary B-tree for grouping or ordering.

    The starter creates an in-memory SQLite `orders(id, customer_id, status, created, amount)` table with 2000 rows. Assign one `CREATE INDEX` statement to `CREATE_INDEX`; the harness runs it, then asks SQLite for `EXPLAIN QUERY PLAN` of the query and prints what the plan does together with the actual result. The first line of standard input is the parameter.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      db = sqlite3.connect(":memory:")
      db.execute("CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER NOT NULL, status TEXT NOT NULL, created INTEGER NOT NULL, amount INTEGER NOT NULL)")
      STATUSES = ["paid", "pending", "refunded"]
      db.executemany(
          "INSERT INTO orders VALUES (?,?,?,?,?)",
          [(i, i % 50, STATUSES[i % 3], 1000 + (i * 7) % 365, i % 97) for i in range(1, 2001)],
      )
      before = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")}

      CREATE_INDEX = """
      -- write ONE CREATE INDEX statement here
      """

      # === harness (do not edit) ===
      param = int(sys.stdin.read().strip())
      db.execute(CREATE_INDEX)
      new = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='index'")} - before
      QUERY = """SELECT status, COUNT(*) FROM orders WHERE customer_id = ? GROUP BY status ORDER BY status"""
      plan = " | ".join(r[3] for r in db.execute("EXPLAIN QUERY PLAN " + QUERY, (param,)))
      uses_new = any(n in plan for n in new)
      print(json.dumps({"covering": "COVERING INDEX" in plan and uses_new, "temp_btree": "TEMP B-TREE" in plan, "rows": [list(r) for r in db.execute(QUERY, (param,))]}))
  test_cases:
  - stdin: |
      5
    expected: '{"covering": true, "temp_btree": false, "rows": [["paid", 13], ["pending", 13], ["refunded", 14]]}'
    hidden: false
    weight: 1
  - stdin: |
      20
    expected: '{"covering": true, "temp_btree": false, "rows": [["paid", 13], ["pending", 13], ["refunded", 14]]}'
    hidden: true
    weight: 1
  - stdin: |
      33
    expected: '{"covering": true, "temp_btree": false, "rows": [["paid", 14], ["pending", 13], ["refunded", 13]]}'
    hidden: true
    weight: 1
  explanation: A covering index contains every column the query reads, so the table rows are never fetched. Putting `status` right after `customer_id` also delivers the rows already grouped and sorted.
- id_key: d62-mcq-leftmost-prefix
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 62 — Composite index order.** There is an index on `orders(customer_id, status, created)`. Which query CANNOT use the index to seek (it can at best scan the whole index)?'
  multiple: false
  options:
  - text: '`WHERE status = ''paid'' AND created > 1200`'
    correct: true
  - text: '`WHERE customer_id = 7`'
    correct: false
  - text: '`WHERE customer_id = 7 AND status = ''paid''`'
    correct: false
  - text: '`WHERE customer_id = 7 AND status = ''paid'' AND created > 1200`'
    correct: false
  explanation: A B-tree composite index is sorted by its first column, then the second within equal firsts, and so on. A query must constrain a leftmost prefix to seek. Without customer_id the matching rows are scattered throughout the index.
- id_key: d62-mcq-index-killers
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: '**Day 62 — Why the index is ignored.** There is a normal B-tree index on `users(email)`. Which predicate stops the planner from using it for an index seek?'
  multiple: false
  options:
  - text: '`WHERE email = ''a@x.com''`'
    correct: false
  - text: '`WHERE email LIKE ''a%''` under a binary or case-sensitive collation'
    correct: false
  - text: '`WHERE LOWER(email) = ''a@x.com''`'
    correct: true
  - text: '`WHERE email >= ''a'' AND email < ''b''`'
    correct: false
  explanation: Wrapping the indexed column in a function hides it from the index. Fix it by indexing the expression (`CREATE INDEX ON users(LOWER(email))`) or normalising data on write. Prefix searches and ranges can seek.
- id_key: d63-second-paid-order
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 63 — Revision: second paid order.** For every customer with at least two 'paid' orders, return `customer_id, order_id, amount` of their second paid order when ordered by order_date then id. Ignore NULL customer_ids. Order by customer_id.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, 2, 300], [2, 9, 600]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,3,70,'paid','2024-03-01',NULL),(12,5,10,'refunded','2024-03-02',NULL);
    expected: '[[1, 2, 300], [2, 9, 600], [3, 11, 70]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO orders VALUES (11,4,70,'paid','2024-03-01',NULL),(12,4,71,'paid','2024-03-01',NULL);
    expected: '[[1, 2, 300], [2, 9, 600], [4, 12, 71]]'
    hidden: true
    weight: 1
  explanation: Filter before numbering so refunded and pending orders do not take a position.
- id_key: d63-payroll-share
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 63 — Revision: payroll share.** Return `department, pct` where pct is the department's share of the total salary paid to employees that belong to a department, as an integer percent rounded to the nearest whole number (`CAST(ROUND(100.0 * dept_total / grand_total) AS INTEGER)`). Order by pct descending then department name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE departments (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
      INSERT INTO departments VALUES (1,'Engineering'),(2,'Sales'),(3,'HR'),(4,'Legal');
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Engineering", 49], ["Sales", 37], ["HR", 13]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Lata',1,2,150000,2022,NULL),(13,'Mohan',4,NULL,95000,2024,1000);
    expected: '[["Engineering", 51], ["Sales", 31], ["HR", 11], ["Legal", 6]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO employees VALUES (12,'Zed',3,9,175000,2010,NULL);
      INSERT INTO departments VALUES (5,'Ops');
    expected: '[["Engineering", 43], ["Sales", 33], ["HR", 24]]'
    hidden: true
    weight: 1
  explanation: A scalar subquery supplies the grand total next to the grouped sums. Multiplying by 100.0 first avoids integer division.
- id_key: d63-overpaid-reports
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 63 — Revision: managers with a better-paid report.** Return `manager, reports` where reports counts the direct reports (anyone, not only better-paid ones) of managers having AT LEAST ONE direct report who earns as much as or more than the manager. Order by manager name. (The seed has none; hidden tests add some.)

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Nila',3,9,95000,2024,NULL),(13,'Omar',3,9,70000,2024,NULL),(14,'Pia',1,6,100000,2024,NULL);
    expected: '[["Farid", 1], ["Indu", 2]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Zoe',1,4,120000,2024,NULL);
    expected: '[["Dev", 1]]'
    hidden: true
    weight: 1
  explanation: EXISTS answers the 'at least one' condition while a separate correlated count reports all direct reports; a plain join-and-count would only count the qualifying ones.
- id_key: d63-cumulative-spend
  type: coding
  difficulty: advanced
  points: 4
  prompt: |-
    **Day 63 — Revision: cumulative customer spend.** Customers ranked by total of their 'paid' orders (highest first, ties by name). Return `name, total, cumulative` where cumulative is the running sum of totals in that ranking. Only customers with at least one paid order are listed. Order by total descending then name.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT);
      INSERT INTO customers VALUES (1,'Ana','Pune'),(2,'Ben','Delhi'),(3,'Cara',NULL),(4,'Dan','Pune'),(5,'Eli','Mumbai'),(6,'Fay','Delhi');
      CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, amount INTEGER NOT NULL, status TEXT NOT NULL, order_date TEXT NOT NULL, coupon TEXT);
      INSERT INTO orders VALUES
        (1,1,500,'paid','2024-01-05',NULL),
        (2,1,300,'paid','2024-01-20','SAVE10'),
        (3,2,700,'refunded','2024-02-02',NULL),
        (4,2,200,'paid','2024-02-14',NULL),
        (5,3,150,'paid','2024-02-20','SAVE10'),
        (6,1,900,'paid','2024-03-01',NULL),
        (7,4,400,'pending','2024-03-05',NULL),
        (8,5,250,'paid','2024-03-09','FREESHIP'),
        (9,2,600,'paid','2024-03-15',NULL),
        (10,NULL,100,'paid','2024-03-20',NULL);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[["Ana", 1700, 1700], ["Ben", 800, 2500], ["Eli", 250, 2750], ["Cara", 150, 2900]]'
    hidden: false
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Pune'),(8,'Hana',NULL);
      INSERT INTO orders VALUES (11,7,800,'paid','2024-04-01',NULL),(12,NULL,50,'paid','2024-04-02',NULL);
    expected: '[["Ana", 1700, 1700], ["Ben", 800, 2500], ["Gus", 800, 3300], ["Eli", 250, 3550], ["Cara", 150, 3700]]'
    hidden: true
    weight: 1
  - stdin: |-
      INSERT INTO customers VALUES (7,'Gus','Chennai');
      INSERT INTO orders VALUES (11,6,120,'paid','2024-04-03',NULL),(12,7,999,'refunded','2024-04-04','SAVE10');
    expected: '[["Ana", 1700, 1700], ["Ben", 800, 2500], ["Eli", 250, 2750], ["Cara", 150, 2900], ["Fay", 120, 3020]]'
    hidden: true
    weight: 1
  explanation: Aggregate in a CTE, then window over the aggregated rows. Window functions run after GROUP BY, so they could also be written in the same SELECT, but the CTE reads better.
- id_key: d63-subtree-payroll
  type: coding
  difficulty: expert
  points: 5
  prompt: |-
    **Day 63 — Revision: payroll of a whole subtree.** For every employee who has at least one direct report, return `id, name, subtree_total` where subtree_total is the sum of salaries of that employee and everyone below them (direct and indirect reports). Order by id. Hint: recursive CTE that carries the root id of each subtree.

    The starter builds an in-memory SQLite database (SQLite 3.50; window functions and recursive CTEs available). Assign ONE SQL statement to `QUERY`; the harness prints the result rows as JSON. Write an explicit ORDER BY so the order is deterministic. Hidden tests insert extra rows before running your query, so do not hard-code today's data.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sqlite3
      import sys

      SCHEMA = """
      CREATE TABLE employees (id INTEGER PRIMARY KEY, name TEXT NOT NULL, dept_id INTEGER, manager_id INTEGER, salary INTEGER NOT NULL, hire_year INTEGER NOT NULL, bonus INTEGER);
      INSERT INTO employees VALUES
        (1,'Asha',1,NULL,200000,2015,20000),
        (2,'Bala',1,1,150000,2018,NULL),
        (3,'Chitra',1,1,150000,2019,10000),
        (4,'Dev',1,2,120000,2021,NULL),
        (5,'Esha',2,1,140000,2017,30000),
        (6,'Farid',2,5,100000,2020,NULL),
        (7,'Gita',2,5,100000,2022,5000),
        (8,'Hari',3,1,90000,2016,NULL),
        (9,'Indu',3,8,80000,2023,NULL),
        (10,'Jay',NULL,1,110000,2020,0),
        (11,'Kiran',2,5,130000,2019,15000);
      """

      QUERY = """
      -- write ONE SQL statement here
      """

      # === harness (do not edit) ===
      db = sqlite3.connect(":memory:")
      db.executescript(SCHEMA)
      db.executescript(sys.stdin.read())  # extra rows added by hidden tests
      print(json.dumps([list(r) for r in db.execute(QUERY).fetchall()]))
  test_cases:
  - stdin: ''
    expected: '[[1, "Asha", 1370000], [2, "Bala", 270000], [5, "Esha", 470000], [8, "Hari", 170000]]'
    hidden: false
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Ravi',1,4,60000,2024,NULL),(13,'Sita',1,12,50000,2024,NULL);
    expected: '[[1, "Asha", 1480000], [2, "Bala", 380000], [4, "Dev", 230000], [5, "Esha", 470000], [8, "Hari", 170000], [12, "Ravi", 110000]]'
    hidden: true
    weight: 1
  - stdin: INSERT INTO employees VALUES (12,'Tom',NULL,NULL,10,2024,NULL),(13,'Uma',NULL,12,5,2024,NULL);
    expected: '[[1, "Asha", 1370000], [2, "Bala", 270000], [5, "Esha", 470000], [8, "Hari", 170000], [12, "Tom", 15]]'
    hidden: true
    weight: 1
  explanation: Seed the recursion with every employee as its own root, then walk downwards while keeping the root id so the final GROUP BY can sum per root.
---

# Days 57-63: SQL

Every SQL exercise is a Python question: the starter builds an in-memory SQLite database, you write the SQL into `QUERY`, and the harness prints the rows as JSON. Hidden tests insert extra rows before your query runs, so correct logic beats matching the visible sample. Write explicit `ORDER BY` clauses; the checker compares the exact row order.

## Day 57 - SELECT, WHERE, ORDER BY, NULL

- High earners: two-key sort. Checked by output against seed plus extra rows.
- NULL bonus, total compensation (`COALESCE`), not-in-Pune (`OR ... IS NULL`), employees who manage nobody (`NOT IN` over a NULL list returns nothing), NULLs last, and a paginated `LIMIT`/`OFFSET` page. Each is auto-checked and each hidden case plants a NULL.
- Definition of done: you can explain, out loud, why `= NULL` and `NOT IN (... NULL ...)` misbehave.

## Day 58 - JOINs

- Inner join, LEFT JOIN headcount (zero-employee department), self-join employee to manager, employees earning more than their manager, and the anti-join for customers with no orders (`orders.customer_id` contains NULL on purpose). Auto-checked.

## Day 59 - GROUP BY and HAVING

- Nth highest distinct salary (N is a bound `?` parameter, hidden cases use N=1,3,8,50 so the NULL answer is covered), department stats with `HAVING`, case-insensitive duplicate finder, monthly paid revenue. Auto-checked.

## Day 60 - Subqueries and CTEs

- Correlated subquery above department average, a CTE reused twice (the harness requires `WITH`), `EXISTS`, recursive CTE for org-chart depth and for the full reporting path. Auto-checked.

## Day 61 - Window functions

- `ROW_NUMBER` latest order per customer, `RANK` vs `DENSE_RANK`, `LEAD` with default, `LAG` month-over-month, running total with an explicit frame, top 3 per department. Auto-checked.

## Day 62 - Indexes and EXPLAIN

- Three index-writing tasks. The harness runs `EXPLAIN QUERY PLAN` after your `CREATE INDEX` and prints whether the plan seeks the new index, whether a temp sort remains, and whether the index is covering. Two multiple-choice questions cover composite column order and index-hostile predicates.
- Definition of done (not auto-checked): on a real PostgreSQL table with at least 100k rows, capture `EXPLAIN (ANALYZE, BUFFERS)` before and after each index and write one sentence per query naming the node type change and the timing difference.

## Day 63 - Revision

- Five harder mixed queries (second paid order, payroll share, managers with a better-paid report, cumulative spend, recursive subtree payroll). Auto-checked.
- Definition of done (not auto-checked): redo ten Day 57-62 queries from a blank editor in under 45 minutes without notes, and rewrite any you missed the next day.
