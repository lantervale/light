"""light's web-platform-tests score beside other engines', area by area, as a Markdown table.

  table.py fetch DIR                   the latest aligned master runs of the other engines, from wpt.fyi, into DIR
  table.py render RESULTS DIR [README] the table from light's dated result (RESULTS, a summary.py output with its
                                       .json beside it) and the runs in DIR; written between the README's markers

Every engine is scored against the whole suite: an area's total is the subtests the suite has there, the most any of
the runs counts for each test, and a test without subtests counts as one, passed when its status is PASS.
"""

import datetime
import json
import os
import re
import sys
import textwrap
import urllib.parse
import urllib.request
from collections import defaultdict

ENGINES = [("chrome", "Chrome"), ("firefox", "Firefox"), ("safari", "Safari"), ("ladybird", "Ladybird"), ("servo", "Servo")]
RUNS_API = "https://wpt.fyi/api/runs"
BEGIN = "<!-- wpt table: task wpt:table -->"
END = "<!-- end of wpt table -->"
LINE = re.compile(r"^(\S+)\s+(\d+)/(\d+)\s+(/\S+)")


def fetch(out):
    query = [("label", "master"), ("aligned", "true"), ("max-count", "1")]
    query += [("product", browser) for browser, _ in ENGINES]
    with urllib.request.urlopen(RUNS_API + "?" + urllib.parse.urlencode(query)) as response:
        runs = json.load(response)
    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "runs.json"), "w") as f:
        json.dump(runs, f, indent=1)
    for run in runs:
        urllib.request.urlretrieve(run["results_url"], os.path.join(out, run["browser_name"] + ".json"))


def counted(passed, total, passing):
    return (passed, total) if total else (int(passing), 1)


def load_runs(path):
    with open(os.path.join(path, "runs.json")) as f:
        runs = {run["browser_name"]: run for run in json.load(f)}
    results = {}
    for browser in runs:
        with open(os.path.join(path, browser + ".json")) as f:
            summary = json.load(f)
        results[browser] = {test: counted(*result["c"], result["s"] == "P") for test, result in summary.items()}
    return runs, results


def load_light(path):
    results = {}
    with open(path) as f:
        for line in f:
            match = LINE.match(line)
            if match:
                status, passed, total, test = match.groups()
                results[test] = counted(int(passed), int(total), status == "PASS")
    with open(os.path.splitext(path)[0] + ".json") as f:
        return results, json.load(f)


def area(test):
    return test.split("/")[1]


def by_area(results, suite):
    passed = defaultdict(int)
    for test, (ok, _) in results.items():
        if test in suite:
            passed[area(test)] += min(ok, suite[test])
    return passed


def cell(passed, total, strong=False):
    percent = f"{100 * passed / total:.1f}%"
    count = f"{passed:,} / {total:,}"
    return f"**{percent}**<br>**{count}**" if strong else f"{percent}<br>{count}"


def day(date):
    return datetime.date.fromisoformat(date[:10]).strftime("%-d %B %Y")


def listed(names):
    return names[0] if len(names) == 1 else ", ".join(names[:-1]) + " and " + names[-1]


def section(light_path, runs_path):
    runs, results = load_runs(runs_path)
    light, meta = load_light(light_path)
    engines = [(browser, name) for browser, name in ENGINES if browser in runs]

    suite = defaultdict(int)
    for counts in results.values():
        for test, (_, total) in counts.items():
            suite[test] = max(suite[test], total)
    totals = defaultdict(int)
    for test, total in suite.items():
        totals[area(test)] += total
    areas = sorted(totals, key=lambda name: (-totals[name], name))
    passed = {browser: by_area(results[browser], suite) for browser, _ in engines}
    passed["light"] = by_area(light, suite)
    columns = [browser for browser, _ in engines] + ["light"]

    def row(label, total, count):
        cells = [cell(count(browser), total, browser == "light") for browser in columns]
        return f"| {label} | " + " | ".join(cells) + " |"

    lines = ["| | " + " | ".join(name for _, name in engines) + " | **light** |", "|---" * (len(columns) + 1) + "|"]
    lines.append(row("**Total**", sum(totals.values()), lambda browser: sum(passed[browser].values())))
    for name in areas:
        lines.append(row(name, totals[name], lambda browser, name=name: passed[browser][name]))

    groups = defaultdict(list)
    for browser, name in engines:
        run = runs[browser]
        version = run["browser_version"].removeprefix(name + " ")
        groups[(run["full_revision_hash"][:8], day(run["time_start"]))].append(f"{name} {version}")
    ids = "&".join(f"run_id={runs[browser]['id']}" for browser, _ in engines if "id" in runs[browser])
    others = "; ".join(f"{listed(names)} on wpt `{revision}`, {date}" for (revision, date), names in groups.items())
    covered = sum(suite[test] for test in light if test in suite)
    runs_line = (
        f"Runs: {others} ([wpt.fyi](https://wpt.fyi/results/{'?' + ids if ids else ''})); light {meta['version']} on "
        f"wpt `{meta['wpt'][:8]}`, {day(meta['date'])}."
    )
    scoring = (
        f"Scored as [Blitz](https://blitz.is/wpt) is: a row's total is the whole suite's subtests there (the most any of "
        f"these runs counts, a test without subtests counting as one), so what light does not run counts as failed; "
        f"light's subset covers {covered:,} of the suite's {sum(totals.values()):,} subtests."
    )
    return "\n\n".join(["\n".join(lines)] + [textwrap.fill(text, 118, break_long_words=False) for text in (runs_line, scoring)])


def write_readme(path, text):
    with open(path) as f:
        readme = f.read()
    start, end = readme.index(BEGIN) + len(BEGIN), readme.index(END)
    with open(path, "w") as f:
        f.write(readme[:start] + "\n" + text + "\n" + readme[end:])


def main(args):
    if args[0] == "fetch":
        fetch(args[1])
    elif len(args) > 3:
        write_readme(args[3], section(args[1], args[2]))
    else:
        print(section(args[1], args[2]))


if __name__ == "__main__":
    main(sys.argv[1:])
