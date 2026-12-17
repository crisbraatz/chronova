import unittest

from check_release import PREFIX, latest, notes, validate, version


class ReleaseTests(unittest.TestCase):
    def test_stable_only(self):
        for value in ("1.0", "1.00.0", "1.0.0-rc.1", "1.2.3+build", "1.2.3x"):
            with self.assertRaises(ValueError):
                version(PREFIX + value)

    def test_numeric_and_scoped(self):
        tags = [PREFIX + v for v in ("1.10.0", "1.9.9", "2.0.0-beta")]
        self.assertEqual(latest(tags + ["other-v9.0.0"]), tags[0])

    def test_history(self):
        old, new = PREFIX + "1.0.0", PREFIX + "1.0.1"
        self.assertIsNone(validate(old, [old], [[]]))
        self.assertEqual(validate(new, [old, new], [[old]]), old)
        for tag, tags, history in [(old, [old, new], [new]), (new, [old], [old]),
                                   (new, [old, new], []), (new, [old, new], [old, new])]:
            with self.assertRaises(ValueError):
                validate(tag, tags, [history])

    def test_notes(self):
        body = "## [1.0.0] - date\n### Added\n- Feature\n"
        self.assertEqual(notes(body + "## 0.9.0\n- Old", "1.0.0"), "### Added\n- Feature\n")
        for bad in ("", body * 2, "## 1.0.0\n### Added\n", "## 1.0.01\n- Other"):
            with self.assertRaises(ValueError):
                notes(bad, "1.0.0")


if __name__ == "__main__":
    unittest.main()
