import json
import os
import pathlib
import subprocess
import sys
import time
import urllib.error
import urllib.request

light, seconds, first = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
page = 'http://127.0.0.1:9490/page.html'
server = subprocess.Popen([sys.executable, '-m', 'http.server', '9490', '--bind', '127.0.0.1', '--directory', 'trial'], stderr=subprocess.DEVNULL)
tmp = pathlib.Path(os.environ['RUNNER_TEMP'])


def ask(port, method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(f'http://127.0.0.1:{port}{path}', data, {'Content-Type': 'application/json'}, method=method)
    try:
        return json.load(urllib.request.urlopen(request, timeout=90))['value']
    except urllib.error.HTTPError as refused:
        print(method, path, refused.read()[:300], flush=True)
        raise


def held(pid):
    if sys.platform == 'darwin':
        return int(subprocess.run(['ps', '-o', 'rss=', '-p', str(pid)], capture_output=True, text=True).stdout or 0) // 1024
    for line in open(f'/proc/{pid}/status'):
        if line.startswith('VmRSS'):
            return int(line.split()[1]) // 1024
    return -1


lights = []
for port in range(first, first + 5):
    own = tmp / f'light-{port}'
    own.mkdir()
    env = dict(os.environ, EMBER_HIDDEN='1', EMBER_HIDDEN_FPS='240', EMBER_CRASH_DIR=str(own), HOME=str(own))
    log = open(own / 'log', 'w')
    command = [light, 'drive', f'--address=127.0.0.1:{port}', f'--dir={own}/dir', page]
    lights.append((port, subprocess.Popen(command, env=env, stdout=log, stderr=log)))

for port, _ in lights:
    for _ in range(300):
        try:
            ask(port, 'GET', '/status')
            break
        except Exception:
            time.sleep(0.2)
    session = ask(port, 'POST', '/session', {'capabilities': {}})['sessionId']
    ask(port, 'POST', f'/session/{session}/url', {'url': page})
    count = ask(port, 'POST', f'/session/{session}/execute/sync', {'script': 'return document.querySelectorAll("div").length', 'args': []})
    print(port, 'shows', count, 'boxes', flush=True)

began = time.time()
while time.time() - began < seconds:
    rows = [held(p.pid) if p.poll() is None else 'ended %s' % p.returncode for _, p in lights]
    print(f'{time.time() - began:4.0f} s', *rows, 'MB', flush=True)
    if sum(r for r in rows if isinstance(r, int)) > 12000:
        print('over 12 GB together: stopped')
        break
    time.sleep(10)

for _, p in lights:
    p.kill()
server.kill()
for port, _ in lights:
    print(port, (tmp / f'light-{port}' / 'log').read_text()[-400:])
