"""The ports of the tests' servers for a run among others on one machine.

WPT_PORTS=N, from 1 to 9, gives a run a hundred ports of its own from 20000 + 100 N, each server at the place its
default port has in its own hundred (http 8000 at +0, https 8443 at +43, ws 8888 at +88…), so that runs with
different numbers never share one. Unset or 0, the servers keep wpt's ports and .wpt/wpt/config.json.
"""

import os

PLACES = {
    "http": [0, 1],
    "http-local": [2],
    "http-public": [3],
    "webtransport-h3": [10],
    "websocket-h3": [11],
    "websocket-h3-https": [11],
    "https": [43, 44],
    "https-local": [45],
    "https-public": [46],
    "dns": [53],
    "ws": [88],
    "wss": [89],
    "h2": [90],
}


def ports(number):
    if not 1 <= number <= 9:
        raise ValueError(f"WPT_PORTS is a number from 1 to 9, not {number}")
    base = 20000 + 100 * number
    return {server: [base + place for place in places] for server, places in PLACES.items()}


def from_environment(environ=os.environ):
    number = environ.get("WPT_PORTS", "") or "0"
    return None if number == "0" else ports(int(number))
