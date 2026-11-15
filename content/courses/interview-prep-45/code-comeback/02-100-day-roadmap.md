---
kind: lesson
id_key: interview-prep-45/code-comeback/roadmap
course: interview-prep-45
section: code-comeback
section_title: "100-Day Code Comeback"
section_position: 100
section_group: Personal practice
title: "100-Day Code Comeback Roadmap"
position: 1
estimated_minutes: 20
source:
  - "100-Day Coding Comeback Plan (user supplied)"
---

# Your 100-Day Code Comeback

This is your complete personal practice plan inside Mindforge. Use the **Code Comeback** assessments in this section to write and run code without starting a lab session. For practical browser, framework, and design exercises, complete the build in your local project and use the task and revision notes below as your definition of done.

## Python core

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 1 | Strings & lists | Word-frequency counter, reverse words in a sentence, palindrome check — from a blank file | — |
| 2 | Dicts, sets, tuples, comprehensions | Invert a dict, dedupe a list keeping order, group words by first letter, nested comprehension to flatten a matrix | Redo Day 1 from blank |
| 3 | Functions: *args/**kwargs, defaults, lambda, sorted(key=) | Sort a list of employee dicts by dept then salary desc; show the mutable-default-argument bug and fix it | Redo Day 2 from blank |
| 4 | Closures & decorators | Write @timer, @retry(times=3), @memoize from scratch; explain closures out loud | Redo Day 3 from blank |
| 5 | Iterators & generators | Custom MyRange class with __iter__/__next__; generator that reads a big file line by line; chunk(list, n) | Redo Day 4 from blank |
| 6 | Exceptions & context managers | Custom exception hierarchy for a payment flow; a Timer context manager as a class AND with contextlib | Redo Day 5 from blank |
| 7 | Revision: Week 1 | Redo Days 1–6 tasks from blank, timed. Fill Confidence for each. | Whole week |

## Python OOP & stdlib

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 8 | Classes, @property, classmethod/staticmethod | BankAccount with deposit/withdraw validation, balance as @property, from_dict() classmethod | Redo Day 6 from blank · skim Day 1 notes |
| 9 | Inheritance, super(), MRO, ABCs | Shape hierarchy with an abstract area(); explain MRO with a diamond example | Redo Day 8 from blank · skim Day 2 notes |
| 10 | Dunder methods | Vector class with __add__, __eq__, __repr__, __len__, __getitem__; Money class with __lt__ for sorting | Redo Day 9 from blank · skim Day 3 notes |
| 11 | dataclasses, typing, Enum | Model Order → OrderItem with total(), Status enum, full type hints | Redo Day 10 from blank · skim Day 4 notes |
| 12 | File I/O, JSON, CSV, pathlib, datetime | Read an expenses CSV, total by category & month, write the summary to JSON | Redo Day 11 from blank · skim Day 5 notes |
| 13 | collections, itertools, functools | Redo Day 1–2 tasks using Counter/defaultdict/deque; groupby, lru_cache, partial | Redo Day 12 from blank · skim Day 6 notes |
| 14 | Revision: Week 2 + mini project | Build a CLI todo app with JSON storage (no AI). Redo any Week 1 task with Confidence ≤3. | Whole week |

## JavaScript core

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 15 | var/let/const, hoisting, scope, TDZ | 10 predict-the-output snippets — write the answer first, then run | Redo Day 13 from blank · skim Day 8 notes |
| 16 | Closures in JS | counter factory, once(fn), memoize(fn) in JS | Redo Day 15 from blank · skim Day 9 notes |
| 17 | this, call/apply/bind | Implement Function.prototype.myBind / myCall; explain 'this' in arrow vs normal functions | Redo Day 16 from blank · skim Day 10 notes |
| 18 | Prototypes & classes | Same inheritance done with prototypes and with class syntax | Redo Day 17 from blank · skim Day 11 notes |
| 19 | Array methods | Polyfills: myMap, myFilter, myReduce; groupBy(arr, fn) | Redo Day 18 from blank · skim Day 12 notes |
| 20 | Objects: spread, destructuring, copies | deepClone, deepEqual, flatten nested object to dot-keys | Redo Day 19 from blank · skim Day 13 notes |
| 21 | Revision: Week 3 (+ Week 1) | Redo Days 15–20 from blank; re-do 2 Python tasks from Week 1. | Whole week |

## Async JS + TypeScript

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 22 | Event loop: micro vs macrotasks | 10 setTimeout/Promise output puzzles — predict, then run | Redo Day 20 from blank · skim Day 15 notes |
| 23 | Promises | sleep(ms), promisify(fn), chaining with proper error handling | Redo Day 22 from blank · skim Day 16 notes |
| 24 | Promise combinators | Implement Promise.all, allSettled, race from scratch | Redo Day 23 from blank · skim Day 17 notes |
| 25 | async/await patterns | fetchWithTimeout (AbortController), retry with backoff, run N tasks with concurrency limit | Redo Day 24 from blank · skim Day 18 notes |
| 26 | debounce, throttle, event delegation | Write debounce & throttle from scratch; one listener handling clicks for a whole list | Redo Day 25 from blank · skim Day 19 notes |
| 27 | TypeScript essentials | Type an API response; generics, unions + narrowing, Partial/Pick/Omit/Record | Redo Day 26 from blank · skim Day 20 notes |
| 28 | Revision: Week 4 + mini project | Vanilla JS todo with localStorage. Re-do weakest Week 2 task. | Whole week |

## React basics

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 29 | JSX, props, state | Counter, toggle, controlled input — no create-app templates copied | Redo Day 27 from blank · skim Day 22 notes |
| 30 | useEffect & cleanup | Stopwatch with start/stop/reset; window-resize listener with cleanup | Redo Day 29 from blank · skim Day 23 notes |
| 31 | Lists, keys, conditional rendering | Todo list: add, edit, delete, filter (all/active/done) | Redo Day 30 from blank · skim Day 24 notes |
| 32 | Forms & validation | Signup form with field errors and submit disable — no form library | Redo Day 31 from blank · skim Day 25 notes |
| 33 | Data fetching | Users list with loading/error states; useFetch hook that aborts on unmount | Redo Day 32 from blank · skim Day 26 notes |
| 34 | Custom hooks | useDebounce, useLocalStorage, usePrevious | Redo Day 33 from blank · skim Day 27 notes |
| 35 | Revision: Week 5 (+ Week 3) | Rebuild Days 29–34 components from blank; redo 2 JS polyfills. | Whole week |

## React machine coding

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 36 | useReducer + Context | Shopping cart: add, remove, change qty, total — state in context | Redo Day 34 from blank · skim Day 29 notes |
| 37 | Performance: memo, useMemo, useCallback | Find a slow list re-render with React DevTools Profiler and fix it; note when NOT to memo | Redo Day 36 from blank · skim Day 30 notes |
| 38 | Machine coding: autocomplete | Search box with debounce, API call, keyboard up/down/enter, highlight match | Redo Day 37 from blank · skim Day 31 notes |
| 39 | Machine coding: pagination & infinite scroll | Paginated table + infinite scroll with IntersectionObserver | Redo Day 38 from blank · skim Day 32 notes |
| 40 | Machine coding: UI widgets | Modal, tabs, accordion, star rating — keyboard accessible | Redo Day 39 from blank · skim Day 33 notes |
| 41 | Machine coding: recursive UI | Nested file explorer (add/delete folder) or nested comment thread | Redo Day 40 from blank · skim Day 34 notes |
| 42 | Revision: Week 6 + timed build | 90-min machine coding: Kanban board. Redo weakest Week 4 task. | Whole week |

## Django & DRF

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 43 | Django setup, models, migrations, admin | Library app (Author, Book, Member, Loan) from blank project | Redo Day 41 from blank · skim Day 36 notes |
| 44 | ORM queries | Write 15 queries: filter, Q, F, annotate, aggregate, values, distinct | Redo Day 43 from blank · skim Day 37 notes |
| 45 | N+1: select_related / prefetch_related | Create an N+1, count queries with connection.queries, fix it | Redo Day 44 from blank · skim Day 38 notes |
| 46 | DRF serializers & viewsets | CRUD API for Books: nested serializer, custom validate(), router | Redo Day 45 from blank · skim Day 39 notes |
| 47 | Auth & permissions | JWT login; custom permission class; object-level 'only owner can edit' | Redo Day 46 from blank · skim Day 40 notes |
| 48 | Middleware, signals, management commands | Request-timing middleware, post_save signal, a cleanup command | Redo Day 47 from blank · skim Day 41 notes |
| 49 | Revision: Week 7 (+ Week 5) | Rebuild the Library API from blank in 2 hrs; redo one React hook. | Whole week |

## FastAPI & backend

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 50 | FastAPI + Pydantic | CRUD for Notes with validation and correct status codes | Redo Day 48 from blank · skim Day 43 notes |
| 51 | Dependency injection & errors | get_current_user dependency, DB session dependency, custom exception handlers | Redo Day 50 from blank · skim Day 44 notes |
| 52 | Pagination, filtering, sorting | Offset AND cursor pagination; explain trade-offs | Redo Day 51 from blank · skim Day 45 notes |
| 53 | Celery background jobs | Send-email task with retry/backoff; explain when to use a queue | Redo Day 52 from blank · skim Day 46 notes |
| 54 | Caching with Redis | Cache-aside on a slow endpoint with TTL + invalidation on update | Redo Day 53 from blank · skim Day 47 notes |
| 55 | REST API design | Idempotency keys, versioning, status codes; build a file-upload endpoint | Redo Day 54 from blank · skim Day 48 notes |
| 56 | Revision: Week 8 + mini project | URL shortener API with tests. Redo weakest Week 6 widget. | Whole week |

## SQL

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 57 | SELECT, WHERE, ORDER BY, NULLs | 15 basic queries on an employees/orders schema | Redo Day 55 from blank · skim Day 50 notes |
| 58 | JOINs | Inner, left, self-join (employee → manager), anti-join (customers with no orders) | Redo Day 57 from blank · skim Day 51 notes |
| 59 | GROUP BY, HAVING | Nth highest salary, dept-wise stats, duplicates finder | Redo Day 58 from blank · skim Day 52 notes |
| 60 | Subqueries & CTEs | Rewrite subqueries as CTEs; recursive CTE for an org chart | Redo Day 59 from blank · skim Day 53 notes |
| 61 | Window functions | ROW_NUMBER, RANK, DENSE_RANK, LAG/LEAD, running total, top-3 per group | Redo Day 60 from blank · skim Day 54 notes |
| 62 | Indexes & EXPLAIN | EXPLAIN ANALYZE before/after an index; composite index column order | Redo Day 61 from blank · skim Day 55 notes |
| 63 | Revision: Week 9 (+ Week 7) | Re-solve 15 SQL queries without notes; redo ORM query set. | Whole week |

## DB design + LLD start

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 64 | Transactions & race conditions | Fix a double-booking bug with transaction.atomic + select_for_update; isolation levels | Redo Day 62 from blank · skim Day 57 notes |
| 65 | Schema design | Design a schema for a multi-tenant SaaS and explain it out loud (shared vs schema-per-tenant) | Redo Day 64 from blank · skim Day 58 notes |
| 66 | SOLID principles | Refactor a messy 200-line 'god class' into clean classes | Redo Day 65 from blank · skim Day 59 notes |
| 67 | Patterns 1: Singleton, Factory, Builder | Notification factory (email/SMS/push); a query Builder | Redo Day 66 from blank · skim Day 60 notes |
| 68 | Patterns 2: Strategy, Observer, Decorator, Adapter | Payment strategies; stock-price observer | Redo Day 67 from blank · skim Day 61 notes |
| 69 | LLD: LRU cache | Build with dict + doubly linked list, then with OrderedDict; add tests | Redo Day 68 from blank · skim Day 62 notes |
| 70 | Revision: Week 10 (+ Week 8) | Redo LRU cache from blank in 30 min; explain SOLID out loud. | Whole week |

## LLD machine coding

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 71 | LLD: Rate limiter | Token bucket + sliding window classes, per-user limits, tests | Redo Day 69 from blank · skim Day 64 notes |
| 72 | LLD: Parking lot | Classes, enums, slot allocation strategy; run a small simulation | Redo Day 71 from blank · skim Day 65 notes |
| 73 | LLD: In-memory KV store | get/set/delete with TTL + BEGIN/COMMIT/ROLLBACK | Redo Day 72 from blank · skim Day 66 notes |
| 74 | LLD: Splitwise | Equal/exact/percent splits, balances, simplify debts | Redo Day 73 from blank · skim Day 67 notes |
| 75 | LLD: Logger library | Levels, formatters, multiple sinks (console/file), thread-safe | Redo Day 74 from blank · skim Day 68 notes |
| 76 | LLD: Game design | Snake & Ladder or Tic-Tac-Toe designed so rules can be swapped | Redo Day 75 from blank · skim Day 69 notes |
| 77 | Revision: Week 11 + timed LLD | 90-min LLD: BookMyShow seat booking. Redo 10 SQL window queries. | Whole week |

## Testing, debugging, concurrency

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 78 | pytest | Fixtures, parametrize — test your LRU cache and rate limiter | Redo Day 76 from blank · skim Day 71 notes |
| 79 | Mocking & API tests | unittest.mock for an external API; test DRF views with APIClient | Redo Day 78 from blank · skim Day 72 notes |
| 80 | Frontend testing | Jest + React Testing Library tests for your autocomplete | Redo Day 79 from blank · skim Day 73 notes |
| 81 | Debugging | pdb/breakpoint(), logging, DevTools; ask Claude for a broken repo and fix it without AI help | Redo Day 80 from blank · skim Day 74 notes |
| 82 | Concurrency in Python | threading vs multiprocessing vs asyncio, GIL; async URL fetcher with a semaphore | Redo Day 81 from blank · skim Day 75 notes |
| 83 | Reading unfamiliar code | Clone an open-source repo, trace one feature end to end, write a 1-page summary | Redo Day 82 from blank · skim Day 76 notes |
| 84 | Revision: Week 12 (+ Week 10) | Write tests for one old project; redo 2 design patterns. | Whole week |

## Tooling + capstone

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 85 | Git in depth | rebase, cherry-pick, resolve a conflict, git bisect to find a bad commit | Redo Day 83 from blank · skim Day 78 notes |
| 86 | Docker | Dockerfile for a Django app + docker-compose with Postgres and Redis | Redo Day 85 from blank · skim Day 79 notes |
| 87 | Security basics | Find & fix SQL injection, XSS, CSRF, CORS, leaked secrets in sample code | Redo Day 86 from blank · skim Day 80 notes |
| 88 | Capstone 1: backend | Expense tracker API (auth, CRUD, filters, monthly summary) | Skim Day 81 notes |
| 89 | Capstone 2: frontend | React UI for the expense tracker (list, form, filters, chart) | Skim Day 82 notes |
| 90 | Capstone 3: ship it | Tests + Docker + README; demo it to yourself out loud | Skim Day 83 notes |
| 91 | Revision: Week 13 (+ Week 11) | Redo your weakest LLD problem; re-read capstone code and refactor. | Whole week |

## Mock interviews

| Day | Focus | Build | Revision |
| --- | --- | --- | --- |
| 92 | Mock: Python round (60 min) | Output-prediction + 3 small coding tasks, timed, talk aloud | Skim Weeks 1–2 notes |
| 93 | Mock: JavaScript round (60 min) | Closures, event loop, 2 polyfills, timed | Fix mistakes from Day 92 mock |
| 94 | Mock: React machine coding (2 hr) | Build a new widget you haven't built before (e.g. calendar or poll app) | Fix mistakes from Day 93 mock |
| 95 | Mock: Backend + SQL (90 min) | Build a small REST API + 5 SQL queries, timed | Fix mistakes from Day 94 mock |
| 96 | Mock: LLD round (60 min) | Design a new system (e.g. elevator or vending machine) on paper, then code core classes | Fix mistakes from Day 95 mock |
| 97 | Weak-area day | Redo your 3 lowest-confidence days from blank | Fix mistakes from Day 96 mock |
| 98 | Revision: Everything | Sort by Confidence; redo every topic rated ≤3. | Whole sheet |
| 99 | Final full mock | Machine coding + LLD + SQL back to back, like a real loop | — |
| 100 | Retrospective | Mark what's solid vs weak; plan your next 30 days | Fix mistakes from Day 99 mock |

