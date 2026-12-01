"""A run of some directories of an area held to light's last run of the whole area: what it gains or loses.

  lane.py DIR BASELINE RESULT DIRECTORY...

DIR holds the other engines' runs (table.py fetch), which give the suite; BASELINE is the whole area's result
(tools/wpt/results/whole), RESULT the new run's summary.txt, each DIRECTORY one the new run ran (css/css-color).
Tests are scored as the README's table does, so the area's score is the baseline's with these directories' tests
replaced by the new run's.
"""

import sys

import table


def results(path):
    out = {}
    with open(path) as f:
        for line in f:
            match = table.LINE.match(line)
            if match:
                status, passed, total, test = match.groups()
                counted, _ = table.counted(int(passed), int(total), status == "PASS")
                out[test] = (status, counted)
    return out


def suite_of(runs_path):
    _, runs = table.load_runs(runs_path)
    suite = {}
    for counts in runs.values():
        for test, (_, total) in counts.items():
            suite[test] = max(suite.get(test, 0), total)
    return suite


def within(test, prefixes):
    for prefix in prefixes:
        if test.startswith(prefix):
            return True
    return False


def score(run, suite, keep):
    """The subtests a run passes among the tests keep takes, each test's count clamped to the suite's."""
    passed = 0
    for test, (_, count) in run.items():
        if test in suite and keep(test):
            passed += min(count, suite[test])
    return passed


def got_worse(before, after):
    if after is None:
        return True
    fewer = after[1] < before[1]
    no_longer_passes = before[0] == "PASS" and after[0] != "PASS"
    return fewer or no_longer_passes


def percent(part, whole):
    return f"{100 * part / whole:.1f}%"


def report(suite, baseline, now, directories):
    prefixes = ["/" + directory.strip("/") + "/" for directory in directories]
    area = "/" + prefixes[0].split("/")[1] + "/"

    def in_lane(test):
        return within(test, prefixes)

    def elsewhere_in_area(test):
        return test.startswith(area) and not in_lane(test)

    total = 0
    for test, count in suite.items():
        if test.startswith(area):
            total += count
    kept = score(baseline, suite, elsewhere_in_area)
    was = score(baseline, suite, in_lane)
    is_now = score(now, suite, in_lane)
    area_was = kept + was
    area_now = kept + is_now

    worse = []
    for test in sorted(baseline):
        if in_lane(test) and got_worse(baseline[test], now.get(test)):
            worse.append(test)

    lines = [
        f"{' '.join(directories)}: {is_now - was:+,} subtests ({was:,} -> {is_now:,})",
        f"{area.strip('/')}: {area_now:,} / {total:,} ({percent(area_now, total)}), "
        f"was {area_was:,} ({percent(area_was, total)})",
    ]
    if worse:
        lines.append(f"{len(worse)} tests got worse:")
    for test in worse:
        status, passed = baseline[test]
        after = "not run"
        if test in now:
            after = f"{now[test][0]} {now[test][1]}"
        lines.append(f"  {status} {passed} -> {after}  {test}")
    return "\n".join(lines)


def main(args):
    print(report(suite_of(args[0]), results(args[1]), results(args[2]), args[3:]))


if __name__ == "__main__":
    main(sys.argv[1:])
