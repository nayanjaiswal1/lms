---
kind: lesson
stable_key: interview-prep-45/code-comeback/roadmap
course: interview-prep-45
section: code-comeback
section_title: Extra Practice Sets
section_position: 100
section_group: Extra practice
position: 0
title: 'Extra Practice: How to Use These Sets'
estimated_minutes: 20
source:
  - 100-Day Coding Comeback Plan (user supplied)
---

# Extra practice sets

This section is optional extra practice for after (or alongside) the main subjects. It is a bank of hands-on coding work, grouped into the same topics as the practice sets that follow this reading. Pick the topics your interview loop covers; you do not need to do them all, or in order.

How to use it:

- **Practice sets.** Each **Extra Practice** assessment after this reading lets you write and run code in the browser, without starting a lab. They are large: treat each one as several sittings of work, not a single test.
- **Builds.** The tables below list a build for each topic. Browser, framework and design builds don't fit an in-browser runner, so do them in a local project and use the description as your definition of done.
- **Revision.** Before starting a new topic, redo the previous topic's build from a blank file. At the end of each block, redo the block's tasks from a blank file against a timer, and note which ones you are still unsure of.

## Python core

| Focus | Build |
| --- | --- |
| Strings & lists | Word-frequency counter, reverse words in a sentence, palindrome check — from a blank file |
| Dicts, sets, tuples, comprehensions | Invert a dict, dedupe a list keeping order, group words by first letter, nested comprehension to flatten a matrix |
| Functions: *args/**kwargs, defaults, lambda, sorted(key=) | Sort a list of employee dicts by dept then salary desc; show the mutable-default-argument bug and fix it |
| Closures & decorators | Write @timer, @retry(times=3), @memoize from scratch; explain closures out loud |
| Iterators & generators | Custom MyRange class with __iter__/__next__; generator that reads a big file line by line; chunk(list, n) |
| Exceptions & context managers | Custom exception hierarchy for a payment flow; a Timer context manager as a class AND with contextlib |
| Review | Redo the tasks above from a blank file, timed. Note which ones you are still unsure of. |

## Python OOP & stdlib

| Focus | Build |
| --- | --- |
| Classes, @property, classmethod/staticmethod | BankAccount with deposit/withdraw validation, balance as @property, from_dict() classmethod |
| Inheritance, super(), MRO, ABCs | Shape hierarchy with an abstract area(); explain MRO with a diamond example |
| Dunder methods | Vector class with __add__, __eq__, __repr__, __len__, __getitem__; Money class with __lt__ for sorting |
| dataclasses, typing, Enum | Model Order → OrderItem with total(), Status enum, full type hints |
| File I/O, JSON, CSV, pathlib, datetime | Read an expenses CSV, total by category & month, write the summary to JSON |
| collections, itertools, functools | Redo the strings, lists and dicts tasks using Counter/defaultdict/deque; groupby, lru_cache, partial |
| Review + mini project | Build a CLI todo app with JSON storage, without AI help. Redo any Python core task you are still unsure of. |

## JavaScript core

| Focus | Build |
| --- | --- |
| var/let/const, hoisting, scope, TDZ | 10 predict-the-output snippets — write the answer first, then run |
| Closures in JS | counter factory, once(fn), memoize(fn) in JS |
| this, call/apply/bind | Implement Function.prototype.myBind / myCall; explain 'this' in arrow vs normal functions |
| Prototypes & classes | Same inheritance done with prototypes and with class syntax |
| Array methods | Polyfills: myMap, myFilter, myReduce; groupBy(arr, fn) |
| Objects: spread, destructuring, copies | deepClone, deepEqual, flatten nested object to dot-keys |
| Review | Redo the tasks above from a blank file; redo 2 Python core tasks. |

## Async JS + TypeScript

| Focus | Build |
| --- | --- |
| Event loop: micro vs macrotasks | 10 setTimeout/Promise output puzzles — predict, then run |
| Promises | sleep(ms), promisify(fn), chaining with proper error handling |
| Promise combinators | Implement Promise.all, allSettled, race from scratch |
| async/await patterns | fetchWithTimeout (AbortController), retry with backoff, run N tasks with concurrency limit |
| debounce, throttle, event delegation | Write debounce & throttle from scratch; one listener handling clicks for a whole list |
| TypeScript essentials | Type an API response; generics, unions + narrowing, Partial/Pick/Omit/Record |
| Review + mini project | Vanilla JS todo with localStorage. Redo your weakest Python OOP task. |

## React basics

| Focus | Build |
| --- | --- |
| JSX, props, state | Counter, toggle, controlled input — no create-app templates copied |
| useEffect & cleanup | Stopwatch with start/stop/reset; window-resize listener with cleanup |
| Lists, keys, conditional rendering | Todo list: add, edit, delete, filter (all/active/done) |
| Forms & validation | Signup form with field errors and submit disable — no form library |
| Data fetching | Users list with loading/error states; useFetch hook that aborts on unmount |
| Custom hooks | useDebounce, useLocalStorage, usePrevious |
| Review | Rebuild the components above from a blank file; redo 2 JS polyfills. |

## React machine coding

| Focus | Build |
| --- | --- |
| useReducer + Context | Shopping cart: add, remove, change qty, total — state in context |
| Performance: memo, useMemo, useCallback | Find a slow list re-render with React DevTools Profiler and fix it; note when NOT to memo |
| Machine coding: autocomplete | Search box with debounce, API call, keyboard up/down/enter, highlight match |
| Machine coding: pagination & infinite scroll | Paginated table + infinite scroll with IntersectionObserver |
| Machine coding: UI widgets | Modal, tabs, accordion, star rating — keyboard accessible |
| Machine coding: recursive UI | Nested file explorer (add/delete folder) or nested comment thread |
| Review + timed build | 90-min machine coding: Kanban board. Redo your weakest async JS task. |

## Django & DRF

| Focus | Build |
| --- | --- |
| Django setup, models, migrations, admin | Library app (Author, Book, Member, Loan) from blank project |
| ORM queries | Write 15 queries: filter, Q, F, annotate, aggregate, values, distinct |
| N+1: select_related / prefetch_related | Create an N+1, count queries with connection.queries, fix it |
| DRF serializers & viewsets | CRUD API for Books: nested serializer, custom validate(), router |
| Auth & permissions | JWT login; custom permission class; object-level 'only owner can edit' |
| Middleware, signals, management commands | Request-timing middleware, post_save signal, a cleanup command |
| Review | Rebuild the Library API from a blank project in 2 hours; redo one React hook. |

## FastAPI & backend

| Focus | Build |
| --- | --- |
| FastAPI + Pydantic | CRUD for Notes with validation and correct status codes |
| Dependency injection & errors | get_current_user dependency, DB session dependency, custom exception handlers |
| Pagination, filtering, sorting | Offset AND cursor pagination; explain trade-offs |
| Celery background jobs | Send-email task with retry/backoff; explain when to use a queue |
| Caching with Redis | Cache-aside on a slow endpoint with TTL + invalidation on update |
| REST API design | Idempotency keys, versioning, status codes; build a file-upload endpoint |
| Review + mini project | URL shortener API with tests. Redo your weakest React widget. |

## SQL

| Focus | Build |
| --- | --- |
| SELECT, WHERE, ORDER BY, NULLs | 15 basic queries on an employees/orders schema |
| JOINs | Inner, left, self-join (employee → manager), anti-join (customers with no orders) |
| GROUP BY, HAVING | Nth highest salary, dept-wise stats, duplicates finder |
| Subqueries & CTEs | Rewrite subqueries as CTEs; recursive CTE for an org chart |
| Window functions | ROW_NUMBER, RANK, DENSE_RANK, LAG/LEAD, running total, top-3 per group |
| Indexes & EXPLAIN | EXPLAIN ANALYZE before/after an index; composite index column order |
| Review | Re-solve 15 SQL queries without notes; redo the Django ORM query set. |

## DB design + LLD start

| Focus | Build |
| --- | --- |
| Transactions & race conditions | Fix a double-booking bug with transaction.atomic + select_for_update; isolation levels |
| Schema design | Design a schema for a multi-tenant SaaS and explain it out loud (shared vs schema-per-tenant) |
| SOLID principles | Refactor a messy 200-line 'god class' into clean classes |
| Patterns 1: Singleton, Factory, Builder | Notification factory (email/SMS/push); a query Builder |
| Patterns 2: Strategy, Observer, Decorator, Adapter | Payment strategies; stock-price observer |
| LLD: LRU cache | Build with dict + doubly linked list, then with OrderedDict; add tests |
| Review | Redo the LRU cache from a blank file in 30 minutes; explain SOLID out loud. |

## LLD machine coding

| Focus | Build |
| --- | --- |
| LLD: Rate limiter | Token bucket + sliding window classes, per-user limits, tests |
| LLD: Parking lot | Classes, enums, slot allocation strategy; run a small simulation |
| LLD: In-memory KV store | get/set/delete with TTL + BEGIN/COMMIT/ROLLBACK |
| LLD: Splitwise | Equal/exact/percent splits, balances, simplify debts |
| LLD: Logger library | Levels, formatters, multiple sinks (console/file), thread-safe |
| LLD: Game design | Snake & Ladder or Tic-Tac-Toe designed so rules can be swapped |
| Review + timed LLD | 90-min LLD: BookMyShow seat booking. Redo 10 SQL window-function queries. |

## Testing, debugging, concurrency

| Focus | Build |
| --- | --- |
| pytest | Fixtures, parametrize — test your LRU cache and rate limiter |
| Mocking & API tests | unittest.mock for an external API; test DRF views with APIClient |
| Frontend testing | Jest + React Testing Library tests for your autocomplete |
| Debugging | pdb/breakpoint(), logging, DevTools; take a small project with a planted bug and fix it without AI help |
| Concurrency in Python | threading vs multiprocessing vs asyncio, GIL; async URL fetcher with a semaphore |
| Reading unfamiliar code | Clone an open-source repo, trace one feature end to end, write a 1-page summary |
| Review | Write tests for one earlier project; redo 2 design patterns. |

## Tooling + capstone

| Focus | Build |
| --- | --- |
| Git in depth | rebase, cherry-pick, resolve a conflict, git bisect to find a bad commit |
| Docker | Dockerfile for a Django app + docker-compose with Postgres and Redis |
| Security basics | Find & fix SQL injection, XSS, CSRF, CORS, leaked secrets in sample code |
| Capstone 1: backend | Expense tracker API (auth, CRUD, filters, monthly summary) |
| Capstone 2: frontend | React UI for the expense tracker (list, form, filters, chart) |
| Capstone 3: ship it | Tests + Docker + README; demo it to yourself out loud |
| Review | Redo your weakest LLD problem; re-read the capstone code and refactor it. |

## Mock interviews

| Focus | Build |
| --- | --- |
| Mock: Python round (60 min) | Output-prediction + 3 small coding tasks, timed, talk aloud |
| Mock: JavaScript round (60 min) | Closures, event loop, 2 polyfills, timed |
| Mock: React machine coding (2 hr) | Build a new widget you haven't built before (e.g. calendar or poll app) |
| Mock: Backend + SQL (90 min) | Build a small REST API + 5 SQL queries, timed |
| Mock: LLD round (60 min) | Design a new system (e.g. elevator or vending machine) on paper, then code core classes |
| Weak areas | Redo the 3 topics you are least sure of from a blank file |
| Full review | Go through every topic and redo each one you are still unsure of. |
| Final full mock | Machine coding + LLD + SQL back to back, like a real loop |
| Retrospective | Mark what is solid and what is weak; plan what to practise next |
