"""count.py <light> <corpus page folder> <replay> <wgpu library> <new out folder> <url> <host,host>"""
import json, os, subprocess, sys, time, urllib.request
light, corpus, replay, library, out, url, hosts = sys.argv[1:]
BASE = 'http://127.0.0.1:4474'

def call(method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(BASE + path, data=data, method=method)
    return json.load(urllib.request.urlopen(request, timeout=60))['value']

def counts():
    time.sleep(1.2)
    return json.load(open(out + '/counts.json')) or {}

def difference(after, before):
    calls = {k: v['Calls'] - before.get(k, {'Calls': 0})['Calls'] for k, v in after.items()}
    spent = sum(v['In'] for v in after.values()) - sum(v['In'] for v in before.values())
    top = sorted(calls.items(), key=lambda c: -c[1])[:8]
    return sum(calls.values()), spent / 1e6, top

os.makedirs(out + '/crash')
server = subprocess.Popen([replay, '-dir', corpus, '-listen', '127.0.0.1:8455'], stdout=open(out + '/replay.log', 'w'), stderr=subprocess.STDOUT)
env = {'PATH': '/usr/bin:/bin', 'TMPDIR': os.environ['TMPDIR'], 'HOME': out, 'EMBER_CRASH_DIR': out + '/crash',
       'EMBER_WGPU_LIB': library, 'EMBER_HIDDEN': '1', 'EMBER_SCALE': '2', 'EMBER_HIDDEN_FPS': '60', 'LIGHT_COUNTS': out + '/counts.json'}
names = ';'.join(h + '=127.0.0.1:8455' for h in hosts.split(','))
browser = subprocess.Popen([light, 'drive', '--address=127.0.0.1:4474', '--host-map=' + names, '--trust-ca=' + corpus + '/ca.pem'],
                           env=env, stdout=open(out + '/light.log', 'w'), stderr=subprocess.STDOUT)
try:
    for _ in range(80):
        try:
            call('GET', '/status'); break
        except OSError:
            time.sleep(0.25)
    session = '/session/' + call('POST', '/session', {'capabilities': {}})['sessionId']
    call('POST', session + '/window/rect', {'width': 1280, 'height': 800})
    before = counts() if os.path.exists(out + '/counts.json') else {}
    call('POST', session + '/url', {'url': url})
    time.sleep(8)
    loaded = counts()
    print('load', *difference(loaded, before))
    print(call('POST', session + '/execute/sync', {'script': 'return [document.title, document.getElementsByTagName("*").length]', 'args': []}))
    rested = counts(); time.sleep(5); after = counts()
    print('5 s at rest', *difference(after, rested))
    for i in range(20):
        call('POST', session + '/actions', {'actions': [{'type': 'wheel', 'id': 'w', 'actions': [{'type': 'scroll', 'x': 600, 'y': 400, 'deltaX': 0, 'deltaY': 300, 'duration': 100}]}]})
    print('20 wheel scrolls', *difference(counts(), after))
    print('memory MB', int(subprocess.check_output(['ps', '-o', 'rss=', '-p', str(browser.pid)])) // 1024)
finally:
    browser.terminate(); server.terminate()
