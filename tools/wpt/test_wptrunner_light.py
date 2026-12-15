import itertools
import sys
import types
import unittest

# wptrunner is wpt's own, not on this test's path: what wptrunner_light
# takes of it stands in here, its WebDriverBrowser keeping a port from
# its first use as wptrunner's does.
free_ports = itertools.count(50000)


class WebDriverBrowser:
    def __init__(self, logger, **kwargs):
        self._port = None
        self.started_on = []

    @property
    def port(self):
        if self._port is None:
            self._port = next(free_ports)
        return self._port

    def start(self, group_metadata, **kwargs):
        self.started_on.append(self.port)


def stand_in(name, **attrs):
    module = types.ModuleType(name)
    module.__dict__.update(attrs)
    sys.modules[name] = module


stand_in("wptrunner")
stand_in("wptrunner.environment", TestEnvironment=type("TestEnvironment", (), {"build_config": lambda self: None}))
stand_in("wptrunner.browsers")
stand_in("wptrunner.browsers.base", WebDriverBrowser=WebDriverBrowser, get_timeout_multiplier=lambda *a, **k: 1,
         require_arg=lambda *a: None)
stand_in("wptrunner.executors", executor_kwargs=lambda *a, **k: {})
stand_in("wptrunner.executors.executorwebdriver", WebDriverRefTestExecutor=object, WebDriverTestharnessExecutor=object)
stand_in("wptrunner.products", Product=lambda *a, **k: None)

import wptrunner_light  # noqa: E402


class Starts(unittest.TestCase):
    def test_each_start_asks_for_a_free_port(self):
        browser = wptrunner_light.LightBrowser(None, binary="light", hosts=[])
        for _ in range(3):
            browser.start({})
        self.assertEqual(len(set(browser.started_on)), 3, browser.started_on)


if __name__ == "__main__":
    unittest.main()
