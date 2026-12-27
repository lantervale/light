import json
import os
import tempfile
import unittest

import table

RUNS = [
    {
        "id": 11,
        "browser_name": "chrome",
        "browser_version": "158.0.1",
        "full_revision_hash": "67903cd58bad06f6eb145dd58c5ff2822b5204b8",
        "time_start": "2026-11-28T03:28:40.898Z",
    },
    {
        "id": 12,
        "browser_name": "servo",
        "browser_version": "Servo 0.8.0-461f99fc5",
        "full_revision_hash": "67903cd58bad06f6eb145dd58c5ff2822b5204b8",
        "time_start": "2026-11-28T01:00:00.000Z",
    },
]

SUMMARIES = {
    "chrome": {
        "/dom/a.html": {"s": "O", "c": [9, 10]},
        "/dom/b.html": {"s": "O", "c": [2, 2]},
        "/css/r.html": {"s": "P", "c": [0, 0]},
        "/css/s.html": {"s": "F", "c": [0, 0]},
        "/wasm/w.any.js": {"s": "O", "c": [5, 6]},
        "/encoding/e.html": {"s": "O", "c": [3, 3]},
    },
    "servo": {
        "/dom/a.html": {"s": "O", "c": [4, 8]},
        "/dom/b.html": {"s": "O", "c": [1, 2]},
        "/css/r.html": {"s": "P", "c": [0, 0]},
        "/css/s.html": {"s": "P", "c": [0, 0]},
        "/encoding/e.html": {"s": "O", "c": [1, 3]},
    },
}

LIGHT = """\
OK           7/10    /dom/a.html
TIMEOUT      3/4     /dom/b.html  Test timed out
PASS         0/0     /css/r.html
FAIL         0/0     /css/s.html
OK           2/3     /encoding/e.html
OK           1/1     /url/not-in-the-suite.html

6 tests: 1 FAIL, 3 OK, 1 PASS, 1 TIMEOUT; 13/18 subtests pass
"""

CSS = """\
PASS         0/0     /css/r.html
PASS         0/0     /css/s.html

2 tests: 2 PASS; 0/0 subtests pass
"""

META = {"date": "2026-11-30", "version": "v0.2.7", "wpt": "d6179d36cdff2a6285822f3043edbdfa7bdf09e3"}
CSS_META = {"date": "2026-12-01", "area": "css", "wpt": "d6179d36cdff2a6285822f3043edbdfa7bdf09e3"}

SECTION = """\
| | Chrome | Servo | **light** |
|---|---|---|---|
| **Total** | 85.0%<br>17 / 20 | 35.0%<br>7 / 20 | **55.0%**<br>**11 / 20** |
| dom | 91.7%<br>11 / 12 | 41.7%<br>5 / 12 | **75.0%**<br>**9 / 12** |
| wasm | 83.3%<br>5 / 6 | 0.0%<br>0 / 6 | **0.0%**<br>**0 / 6** |
| encoding | 100.0%<br>3 / 3 | 33.3%<br>1 / 3 | **66.7%**<br>**2 / 3** |
| css | 50.0%<br>1 / 2 | 100.0%<br>2 / 2 | **100.0%**<br>**2 / 2** |

Runs: Chrome 158.0.1 and Servo 0.8.0-461f99fc5 on wpt `67903cd5`, 28 November 2026
([wpt.fyi](https://wpt.fyi/results/?run_id=11&run_id=12)); light v0.2.7 on wpt `d6179d36`, 30 November 2026, its `css`
row from all of `css`, 1 December 2026. Servo has no releases: nightly builds.

Scored as [Blitz](https://blitz.is/wpt) is: a row's total is the whole suite's subtests there (the most any of these
runs counts, a test without subtests counting as one), so what light does not run counts as failed; light's runs cover
14 of the 20 subtests of the Total. The Total leaves out `encoding`, as Blitz's page does: its 3 subtests, most of
them one a character of the Japanese, Korean and Chinese legacy encodings, are as many as all the other areas
together."""


class TableTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.TemporaryDirectory()
        self.addCleanup(self.dir.cleanup)
        runs = os.path.join(self.dir.name, "runs")
        os.mkdir(runs)
        with open(os.path.join(runs, "runs.json"), "w") as f:
            json.dump(RUNS, f)
        for browser, summary in SUMMARIES.items():
            with open(os.path.join(runs, browser + ".json"), "w") as f:
                json.dump(summary, f)
        self.runs = runs
        self.light = os.path.join(self.dir.name, "2026-11-30.txt")
        with open(self.light, "w") as f:
            f.write(LIGHT)
        with open(os.path.join(self.dir.name, "2026-11-30.json"), "w") as f:
            json.dump(META, f)
        self.css = os.path.join(self.dir.name, "css-2026-12-01.txt")
        with open(self.css, "w") as f:
            f.write(CSS)
        with open(os.path.join(self.dir.name, "css-2026-12-01.json"), "w") as f:
            json.dump(CSS_META, f)

    def test_section(self):
        self.assertEqual(table.section(self.runs, [self.light, self.css]), SECTION)

    def test_subset_alone(self):
        section = table.section(self.runs, [self.light])
        self.assertIn("| css | 50.0%<br>1 / 2 | 100.0%<br>2 / 2 | **50.0%**<br>**1 / 2** |", section)
        self.assertIn("| **Total** | 85.0%<br>17 / 20 | 35.0%<br>7 / 20 | **50.0%**<br>**10 / 20** |", section)

    def test_readme(self):
        readme = os.path.join(self.dir.name, "README.md")
        with open(readme, "w") as f:
            f.write(f"# light\n\n{table.BEGIN}\nold\n{table.END}\n\nAfter.\n")
        table.write_readme(readme, SECTION)
        with open(readme) as f:
            self.assertEqual(f.read(), f"# light\n\n{table.BEGIN}\n{SECTION}\n{table.END}\n\nAfter.\n")


def run_of(browser, labels, revision="378208ebc46feee4"):
    return {"browser_name": browser, "labels": ["master", *labels], "full_revision_hash": revision}


class Site:
    """wpt.fyi's answer to a query: the newest run of each product that has every label."""

    def __init__(self, runs):
        self.runs = runs

    def ask(self, query):
        labels = [value for key, value in query if key == "label"]
        shas = [value for key, value in query if key == "sha"]
        found = []
        for product in [value for key, value in query if key == "product"]:
            fits = [
                run
                for run in self.runs
                if run["browser_name"] == product
                and set(labels) <= set(run["labels"])
                and all(run["full_revision_hash"].startswith(sha) for sha in shas)
            ]
            found += fits[:1]
        return found


class LatestRuns(unittest.TestCase):
    def test_a_browser_with_releases_is_its_stable_run(self):
        chrome, safari = run_of("chrome", ["stable"]), run_of("safari", ["stable"])
        beta, firefox = run_of("firefox", ["beta"]), run_of("firefox", ["stable"])
        newer, ladybird = run_of("ladybird", ["nightly"], "4ad746aa"), run_of("ladybird", ["nightly"])
        servo = run_of("servo", ["nightly"])
        site = Site([beta, chrome, newer, firefox, run_of("safari", ["preview"]), safari, ladybird, servo])

        self.assertEqual(table.latest(site.ask), [chrome, firefox, safari, ladybird, servo])

    def test_a_nightly_build_without_a_run_beside_them_is_its_latest(self):
        released = [run_of(browser, ["stable"]) for browser in table.RELEASED]
        ladybird, servo = run_of("ladybird", ["nightly"]), run_of("servo", ["nightly"], "b4f5c741")

        self.assertEqual(table.latest(Site([*released, ladybird, servo]).ask), [*released, ladybird, servo])

    def test_a_beta_never_stands_in_for_a_release(self):
        site = Site([run_of("chrome", ["stable"]), run_of("firefox", ["beta"]), run_of("safari", ["stable"])])

        with self.assertRaises(SystemExit):
            table.latest(site.ask)


if __name__ == "__main__":
    unittest.main()
