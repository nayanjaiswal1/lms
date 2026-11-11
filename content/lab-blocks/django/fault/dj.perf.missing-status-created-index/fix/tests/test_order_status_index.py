"""The staff order list filters by status and sorts newest first, so it needs a matching composite index."""

from django.db import connection

from core.testing import *  # noqa: F401,F403

pytestmark = pytest.mark.django_db


@needs_postgres
def test_status_created_index_exists_in_the_database():
    with connection.cursor() as cur:
        cur.execute("SELECT indexdef FROM pg_indexes WHERE tablename = 'orders_order'")
        defs = [row[0] for row in cur.fetchall()]
    assert any("(status, created_at DESC)" in d for d in defs)
