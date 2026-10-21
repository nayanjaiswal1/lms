import os
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from lib.probes.common import Context
from lib.probes.t_test import RC_NO_EVIDENCE, junit_passed, run_pytest


def _ctx(tmp: str, workdir: str) -> Context:
    return Context(base_url="", seed="0" * 8, db_name="", db_url="", workdir=workdir, grader_dir=tmp, tmp_dir=tmp, env={})


class PositiveEvidence(unittest.TestCase):
    def _xml(self, body: str) -> str:
        f = tempfile.NamedTemporaryFile("w", suffix=".xml", delete=False)
        self.addCleanup(os.unlink, f.name)
        f.write(body)
        f.close()
        return f.name

    def test_junit_requires_a_passed_test(self):
        self.assertTrue(junit_passed(self._xml('<testsuites><testsuite tests="2" failures="0" errors="0" skipped="1"/></testsuites>')))
        self.assertFalse(junit_passed(self._xml('<testsuites><testsuite tests="0" failures="0" errors="0" skipped="0"/></testsuites>')))
        self.assertFalse(junit_passed(self._xml('<testsuites><testsuite tests="1" failures="0" errors="0" skipped="1"/></testsuites>')))
        self.assertFalse(junit_passed(self._xml('<testsuites><testsuite tests="2" failures="1" errors="0" skipped="0"/></testsuites>')))
        self.assertFalse(junit_passed("/nonexistent/report.xml"))

    def test_early_exit_zero_is_not_a_pass(self):
        try:
            import pytest  # noqa: F401
        except ImportError:
            self.skipTest("pytest not installed")
        with tempfile.TemporaryDirectory() as tmp:
            work = os.path.join(tmp, "work")
            tests = os.path.join(tmp, "tests")
            os.makedirs(work)
            os.makedirs(tests)
            with open(os.path.join(work, "app.py"), "w") as f:
                f.write("import os\nos._exit(0)\n")
            with open(os.path.join(tests, "test_app.py"), "w") as f:
                f.write("import app\n\ndef test_it():\n    assert False\n")
            ctx = _ctx(tmp, work)
            self.assertEqual(run_pytest(ctx, [os.path.join(tests, "test_app.py")], cwd=work), RC_NO_EVIDENCE)
            with open(os.path.join(work, "app.py"), "w") as f:
                f.write("X = 1\n")
            with open(os.path.join(tests, "test_app.py"), "w") as f:
                f.write("import app\n\ndef test_it():\n    assert app.X == 1\n")
            self.assertEqual(run_pytest(ctx, [os.path.join(tests, "test_app.py")], cwd=work), 0)


if __name__ == "__main__":
    unittest.main()
