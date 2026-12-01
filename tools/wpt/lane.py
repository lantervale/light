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
                out[test] = (status, table.counted(int(passed), int(total), status == "PASS")[0])
    return out


def suite_of(runs_path):
    _, runs = table.load_runs(runs_path)
    suite = {}
    for counts in runs.values():
        for test, (_, total) in counts.items():
            suite[test] = max(suite.get(test, 0), total)
    return suite


def report(suite, baseline, now, directories):
    prefixes = ["/" + directory.strip("/") + "/" for directory in directories]
    area = "/" + prefixes[0].split("/")[1] + "/"
    inside = lambda test: any(test.startswith(prefix) for prefix in prefixes)
    score = lambda run, keep: sum(min(passed, suite[test]) for test, (_, passed) in run.items()
                                  if test in suite and keep(test))
    total = sum(count for test, count in suite.items() if test.startswith(area))
    kept = score(baseline, lambda test: test.startswith(area) and not inside(test))
    was, is_now = score(baseline, inside), score(now, inside)
    worse = sorted(
        (test, baseline[test], now.get(test))
        for test in baseline
        if inside(test) and (test not in now or now[test][1] < baseline[test][1]
                             or baseline[test][0] == "PASS" and now[test][0] != "PASS")
    )
    lines = [
        f"{' '.join(directories)}: {is_now - was:+,} subtests ({was:,} -> {is_now:,})",
        f"{area.strip('/')}: {kept + is_now:,} / {total:,} ({100 * (kept + is_now) / total:.1f}%), "
        f"was {kept + was:,} ({100 * (kept + was) / total:.1f}%)",
    ]
    if worse:
        lines.append(f"{len(worse)} tests got worse:")
        for test, (status, passed), after in worse:
            lines.append(f"  {status} {passed} -> " + (f"{after[0]} {after[1]}" if after else "not run") + f"  {test}")
    return "\n".join(lines)


def main(args):
    print(report(suite_of(args[0]), results(args[1]), results(args[2]), args[3:]))


if __name__ == "__main__":
    main(sys.argv[1:])
