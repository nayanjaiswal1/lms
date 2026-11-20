---
kind: lesson
stable_key: advanced-python-interview/errors-testing/test-databases-and-api-tests
course: advanced-python-interview
section: errors-testing
section_title: Exceptions & Testing
section_position: 4
section_group: Fundamentals
title: Test Databases, API Tests & Fixture Scope
position: 6
estimated_minutes: 20
source:
  - testing.md
---

The Fixtures lesson showed `yield` setup and teardown. This lesson covers what interviews ask next: how fixtures are shared and scoped, how to keep a test database isolated, and what a good API test suite checks.

## Fixture scope, `conftest.py`, `autouse` and params

A fixture is rebuilt for every test by default. `scope` changes how long it lives:

| Scope | Created once per |
|---|---|
| `function` (default) | test |
| `class` | test class |
| `module` | file |
| `session` | whole run |

```text
tests/
├── conftest.py      # fixtures here are visible to every test below, no import
├── test_users.py
└── test_orders.py
```

```text
# conftest.py
import pytest

@pytest.fixture(scope="session")
def app_config():            # expensive, read-only: build once per run
    return load_config()

@pytest.fixture(autouse=True)
def reset_db(db):            # runs around every test without being requested
    yield
    db.clear()

@pytest.fixture(params=["admin", "guest"])
def role(request):           # any test using `role` runs once per param
    return request.param
```

Rule of thumb: widen the scope only for fixtures that are expensive and not mutated by tests. A wide-scope fixture that tests modify leaks state between tests. Fixtures can depend on other fixtures by naming them as parameters, and a fixture may only depend on fixtures of equal or wider scope.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-scope-q1",
      "type": "mcq",
      "prompt": "Where do you put a fixture so every test file in a directory can use it without importing it?",
      "options": [
        { "id": "a", "text": "conftest.py in that directory" },
        { "id": "b", "text": "__init__.py" },
        { "id": "c", "text": "setup.cfg" },
        { "id": "d", "text": "Each test file must import it explicitly" }
      ],
      "correct": "a",
      "explanation": "pytest auto-discovers fixtures in conftest.py and makes them available to tests in that directory and below."
    },
    {
      "id": "errors-testing-scope-q2",
      "type": "mcq",
      "prompt": "A session-scoped fixture returns a mutable list that some tests append to. What goes wrong?",
      "options": [
        { "id": "a", "text": "Later tests see earlier tests' changes, so results depend on test order" },
        { "id": "b", "text": "pytest raises an error at collection" },
        { "id": "c", "text": "The list is copied for each test automatically" },
        { "id": "d", "text": "Nothing; session scope is always safe" }
      ],
      "correct": "a",
      "explanation": "Wide scope means one shared object. Mutations leak across tests, which breaks isolation. Keep wide-scope fixtures read-only or use function scope."
    }
  ]
}
```

## Keeping the test database isolated

Never point tests at production or a shared dev database. The usual options:

| Approach | Use when |
|---|---|
| In-memory SQLite | Fast unit tests that don't depend on engine-specific SQL |
| Dockerized real engine (e.g. Postgres) | Integration tests that must match production behaviour |
| Mocked data layer | Pure unit tests with no I/O at all |

The cleanest isolation inside one test run is a **transaction that is rolled back** after each test: no rebuilding tables, no leftover rows.

```python
import sqlite3
import unittest

class UserRepoTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.conn = sqlite3.connect(":memory:")                       # one DB per class
        cls.conn.execute("CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT UNIQUE)")
        cls.conn.commit()

    def setUp(self):
        self.conn.execute("BEGIN")                                    # each test starts a transaction

    def tearDown(self):
        self.conn.rollback()                                          # and undoes everything it did

    def test_insert_visible_inside_test(self):
        self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")
        count = self.conn.execute("SELECT COUNT(*) FROM users").fetchone()[0]
        self.assertEqual(count, 1)

    def test_previous_test_left_nothing_behind(self):
        count = self.conn.execute("SELECT COUNT(*) FROM users").fetchone()[0]
        self.assertEqual(count, 0)

    def test_unique_constraint_enforced(self):
        self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")
        with self.assertRaises(sqlite3.IntegrityError):
            self.conn.execute("INSERT INTO users (email) VALUES ('a@test.com')")

if __name__ == "__main__":
    unittest.main(argv=["ignored"], exit=False)
```

Best practices to state in an interview: run migrations against the test database so schema drift is caught, build data with factories (e.g. `factory_boy`) instead of hardcoded rows, and have CI create a fresh database on every run. Mocking the ORM (`patch("app.models.User.objects.get")`) is fine for a pure unit test, but it proves nothing about real queries.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-testdb-q1",
      "type": "mcq",
      "prompt": "Why wrap each test in a transaction and roll it back in tearDown?",
      "options": [
        { "id": "a", "text": "It undoes the test's writes quickly, so tests stay independent without recreating the schema" },
        { "id": "b", "text": "It makes the test pass even if assertions fail" },
        { "id": "c", "text": "It lets tests safely run against the production database" },
        { "id": "d", "text": "It replaces the need for a test database" }
      ],
      "correct": "a",
      "explanation": "Rollback restores the pre-test state cheaply, giving isolation and repeatability. It still needs a dedicated test database; it never makes production safe to test against."
    },
    {
      "id": "errors-testing-testdb-q2",
      "type": "mcq",
      "prompt": "Which test needs a real database engine (not a mock or in-memory SQLite)?",
      "options": [
        { "id": "a", "text": "One verifying a Postgres-specific JSONB query or locking behaviour" },
        { "id": "b", "text": "One verifying a pure function that adds two numbers" },
        { "id": "c", "text": "One verifying that a service calls repo.save once" },
        { "id": "d", "text": "One verifying string formatting" }
      ],
      "correct": "a",
      "explanation": "Engine-specific SQL only behaves like production on the same engine. Mocks and SQLite would hide real differences."
    }
  ]
}
```

## What an API test suite should check

For each endpoint, cover these dimensions rather than just the happy path:

1. **Functional**: valid input returns the right result for each supported method.
2. **Status codes**: `200` ok, `201` created, `400` bad request, `401` unauthenticated, `403` forbidden, `404` not found.
3. **Response body**: correct fields and types, nothing missing, nothing extra, and no secrets (passwords, tokens, hashes).
4. **Request validation**: missing required fields and wrong types return `400`; an empty body is handled.
5. **Authn/authz**: no token or a bad token is `401`; a valid token without permission is `403`.
6. **Boundaries and negatives**: empty strings, `null`, special characters, oversized payloads, duplicates (registering the same email twice).

Example matrix for a login endpoint:

| Case | Input | Expected |
|---|---|---|
| Valid login | correct email and password | `200`, token returned |
| Wrong password | valid email, wrong password | `401` |
| Missing email | no email field | `400` |
| Empty password | `""` | `400` |
| Injection attempt | `' OR 1=1 --` | `400` or `401`, no DB error |
| Unknown user | random email | `401` (same as wrong password, so you don't reveal which emails exist) |

Parametrize this matrix (see the parameterized-testing lesson) so each row is its own reported test, and always assert status code **and** body, and check the unauthenticated path alongside the authenticated one.

```knowledge-check
{
  "questions": [
    {
      "id": "errors-testing-apitests-q1",
      "type": "mcq",
      "prompt": "A request carries a valid token, but the user lacks permission for the resource. What status should the API return?",
      "options": [
        { "id": "a", "text": "403 Forbidden" },
        { "id": "b", "text": "401 Unauthorized" },
        { "id": "c", "text": "404 Not Found" },
        { "id": "d", "text": "200 with an empty body" }
      ],
      "correct": "a",
      "explanation": "401 means the caller isn't authenticated (missing or invalid token). 403 means they are authenticated but not allowed."
    },
    {
      "id": "errors-testing-apitests-q2",
      "type": "mcq",
      "prompt": "Why return the same error for \"wrong password\" and \"unknown user\" on login?",
      "options": [
        { "id": "a", "text": "Different errors would let an attacker discover which emails are registered" },
        { "id": "b", "text": "It is faster to implement" },
        { "id": "c", "text": "HTTP forbids different messages" },
        { "id": "d", "text": "It reduces response size" }
      ],
      "correct": "a",
      "explanation": "Distinct responses enable user enumeration. A uniform 401 hides whether the account exists."
    }
  ]
}
```

## Key takeaways

- Share fixtures through `conftest.py`; keep wide-scope fixtures read-only.
- Isolate the database per test with rollback, run migrations on it, never touch production.
- Pick the DB strategy by what the test must prove: logic (mock), SQL (real engine).
- Cover status, body, validation, auth and edge cases for every endpoint, not only the success path.
