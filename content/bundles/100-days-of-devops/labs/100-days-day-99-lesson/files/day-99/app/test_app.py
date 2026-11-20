import unittest

import main


class AppTest(unittest.TestCase):
    def test_parse_qty(self):
        self.assertEqual(main.parse_qty("qty=3"), 3)

    def test_parse_qty_rejects_garbage(self):
        for bad in ("", "qty=abc", "qty=-1", "other=1"):
            with self.assertRaises(ValueError):
                main.parse_qty(bad)

    def test_price(self):
        self.assertEqual(main.price(3), 15)


if __name__ == "__main__":
    unittest.main()
