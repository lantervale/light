import os
import tempfile
import unittest

import lane

SUITE = {"/css/a/x.html": 4, "/css/a/y.html": 1, "/css/a/z.html": 2, "/css/b/w.html": 10, "/dom/d.html": 5}
BASELINE = {
    "/css/a/x.html": ("OK", 1),
    "/css/a/y.html": ("PASS", 1),
    "/css/a/z.html": ("OK", 2),
    "/css/b/w.html": ("OK", 6),
    "/dom/d.html": ("OK", 5),
}


class Lane(unittest.TestCase):
    def test_gain_and_the_areas_score(self):
        now = {"/css/a/x.html": ("OK", 9), "/css/a/y.html": ("PASS", 1), "/css/a/z.html": ("OK", 2)}
        self.assertEqual(lane.report(SUITE, BASELINE, now, ["css/a"]),
                         "css/a: +3 subtests (4 -> 7)\ncss: 13 / 17 (76.5%), was 10 (58.8%)")

    def test_what_got_worse_or_did_not_run(self):
        now = {"/css/a/x.html": ("OK", 0), "/css/a/y.html": ("FAIL", 0)}
        self.assertEqual(lane.report(SUITE, BASELINE, now, ["/css/a/"]), "\n".join([
            "/css/a/: -4 subtests (4 -> 0)",
            "css: 6 / 17 (35.3%), was 10 (58.8%)",
            "3 tests got worse:",
            "  OK 1 -> OK 0  /css/a/x.html",
            "  PASS 1 -> FAIL 0  /css/a/y.html",
            "  OK 2 -> not run  /css/a/z.html",
        ]))

    def test_results_count_a_test_without_subtests_as_one(self):
        with tempfile.NamedTemporaryFile("w", suffix=".txt", delete=False) as f:
            f.write("PASS         0/0     /css/r.html\nOK           2/3     /css/t.html\n\n2 tests: ...\n")
        self.addCleanup(os.remove, f.name)
        self.assertEqual(lane.results(f.name), {"/css/r.html": ("PASS", 1), "/css/t.html": ("OK", 2)})


if __name__ == "__main__":
    unittest.main()
