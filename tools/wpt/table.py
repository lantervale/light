"""light's web-platform-tests score beside other engines', area by area, as a Markdown table.

  table.py fetch DIR                       the latest runs of the other engines, from wpt.fyi, into DIR
  table.py render DIR README RESULTS...    the table from the runs in DIR and light's results (each a summary.py
                                           output with its .json beside it), written between the README's markers,
                                           or printed when README is -

light's first result is its dated run of the subset; each one after it is a run of one whole area, whose tests stand
in for the subset's. Every engine is scored against the whole suite: an area's total is the subtests the suite has
there, the most any of the runs counts for each test, and a test without subtests counts as one, passed when its
status is PASS. A browser that has releases is the latest stable run of it, never a beta or a preview; the others are
nightly builds, on the same web-platform-tests when wpt.fyi has them. The Total leaves out the areas of OUT_OF_TOTAL, as Blitz's page does.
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
RELEASED = ("chrome", "firefox", "safari")
RUNS_API = "https://wpt.fyi/api/runs"
BEGIN = "<!-- wpt table: task wpt:table -->"
END = "<!-- end of wpt table -->"
OUT_OF_TOTAL = ("encoding",)
LINE = re.compile(r"^(\S+)\s+(\d+)/(\d+)\s+(/\S+)")


def ask(query):
    with urllib.request.urlopen(RUNS_API + "?" + urllib.parse.urlencode(query)) as response:
        return json.load(response)


def products(browsers):
    return [("product", browser) for browser in browsers]


def latest(ask):
    master = [("label", "master"), ("max-count", "1")]
    released = ask([*master, ("label", "stable"), ("aligned", "true"), *products(RELEASED)])
    if {run["browser_name"] for run in released} != set(RELEASED):
        raise SystemExit("wpt.fyi has no stable runs of " + listed(RELEASED) + " on the same web-platform-tests")

    nightly = [browser for browser, _ in ENGINES if browser not in RELEASED]
    beside = ask([*master, ("sha", released[0]["full_revision_hash"][:10]), *products(nightly)])
    found = {run["browser_name"] for run in beside}
    missing = [browser for browser in nightly if browser not in found]
    alone = ask([*master, *products(missing)]) if missing else []

    return released + beside + alone


def fetch(out):
    runs = latest(ask)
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


def section(runs_path, light_paths):
    runs, results = load_runs(runs_path)
    light, meta = load_light(light_paths[0])
    whole = []
    for path in light_paths[1:]:
        more, more_meta = load_light(path)
        light.update(more)
        whole.append(more_meta)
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
    counted_areas = [name for name in areas if name not in OUT_OF_TOTAL]
    total = sum(totals[name] for name in counted_areas)
    lines.append(row("**Total**", total, lambda browser: sum(passed[browser][name] for name in counted_areas)))
    for name in areas:
        lines.append(row(name, totals[name], lambda browser, name=name: passed[browser][name]))

    groups = defaultdict(list)
    for browser, name in engines:
        run = runs[browser]
        version = run["browser_version"].removeprefix(name + " ")
        groups[(run["full_revision_hash"][:8], day(run["time_start"]))].append(f"{name} {version}")
    ids = "&".join(f"run_id={runs[browser]['id']}" for browser, _ in engines if "id" in runs[browser])
    others = "; ".join(f"{listed(names)} on wpt `{revision}`, {date}" for (revision, date), names in groups.items())
    covered = sum(suite[test] for test in light if test in suite and area(test) not in OUT_OF_TOTAL)
    wholes = "".join(f", its `{more['area']}` row from all of `{more['area']}`, {day(more['date'])}" for more in whole)
    runs_line = (
        f"Runs: {others} ([wpt.fyi](https://wpt.fyi/results/{'?' + ids if ids else ''})); light {meta['version']} on "
        f"wpt `{meta['wpt'][:8]}`, {day(meta['date'])}{wholes}."
    )
    nightly = [name for browser, name in engines if browser not in RELEASED]
    if nightly:
        runs_line += f" {listed(nightly)} {'has' if len(nightly) == 1 else 'have'} no releases: nightly builds."
    scoring = (
        f"Scored as [Blitz](https://blitz.is/wpt) is: a row's total is the whole suite's subtests there (the most any of "
        f"these runs counts, a test without subtests counting as one), so what light does not run counts as failed; "
        f"light's runs cover {covered:,} of the {total:,} subtests of the Total."
    )
    out = [name for name in OUT_OF_TOTAL if name in totals]
    if out:
        scoring += (
            f" The Total leaves out {listed([f'`{name}`' for name in out])}, as Blitz's page does: its "
            f"{sum(totals[name] for name in out):,} subtests, most of them one a character of the Japanese, Korean and "
            f"Chinese legacy encodings, are as many as all the other areas together."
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
    elif args[2] == "-":
        print(section(args[1], args[3:]))
    else:
        write_readme(args[2], section(args[1], args[3:]))


if __name__ == "__main__":
    main(sys.argv[1:])
