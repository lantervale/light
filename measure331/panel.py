"""Opens Wikipedia's language panel in a driven light, through the replay."""
import json, os, signal, subprocess, sys, time, urllib.request, base64

S = os.environ["KIT"]
LANG = os.environ.get("WIKI", "fr")
PAGE = "https://" + LANG + ".wikipedia.org/wiki/Jean-Luc_M%C3%A9lenchon"
DRIVER = "127.0.0.1:4493"
OPEN = "document.querySelector('#p-lang-btn-checkbox, #p-lang-btn label, .mw-interlanguage-selector')"
SHOWN = "var m = document.querySelector('.uls-menu, .uls-rewrite'); return m && m.getBoundingClientRect().height > 50 ? m.className + ' ' + m.querySelectorAll('li').length : ''"


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request("http://" + DRIVER + path, data, {"Content-Type": "application/json"}, method=method)
    with urllib.request.urlopen(req, timeout=120) as r:
        return json.load(r)["value"]


def run(binary, tag, record=False, level="touched", v8log=""):
    port = "8453"
    replay = subprocess.Popen([S + "/bin/replay", "-dir", S + "/wiki/rec-" + LANG, "-listen", "127.0.0.1:" + port]
                              + (["-record"] if record else []), stderr=open(S + "/wiki/replay.log", "w"))
    time.sleep(1.5)
    home = S + "/wiki/home-" + tag
    subprocess.run(["rm", "-rf", home])
    env = dict(os.environ, EMBER_HIDDEN="1", EMBER_HIDDEN_FPS="60", EMBER_WGPU_LIB=S + "/libwgpu_native.dylib",
               LIGHT_DIR=home, LIGHT_TALLY=S + "/wiki/tally-" + tag + ".tsv")
    if v8log:
        env["LIGHT_V8LOG"] = v8log
    hosts = ";".join(h + "=127.0.0.1:" + port for h in ("wikipedia.org", "wikimedia.org"))
    light = subprocess.Popen([binary, "drive", "--address", DRIVER, "--host-map", hosts, "--trust-ca", S + "/wiki/rec-" + LANG + "/ca.pem"],
                             env=env, stderr=open(S + "/wiki/light-" + tag + ".log", "w"), stdout=subprocess.DEVNULL)
    try:
        for _ in range(100):
            try:
                call("GET", "/status"); break
            except OSError:
                time.sleep(0.1)
        sid = call("POST", "/session", {"capabilities": {}})["sessionId"]
        at = "/session/" + sid
        ask = lambda js: call("POST", at + "/execute/sync", {"script": js, "args": []})
        call("POST", at + "/window/rect", {"width": 1280, "height": 800})
        call("POST", at + "/url", {"url": PAGE})
        time.sleep(6)
        if not ask("return !!" + OPEN):
            print(ask("return Array.from(document.querySelectorAll('[id*=lang]')).map(e => e.tagName + '#' + e.id + '.' + e.className).join('\\n')"))
            return
        if level:
            call("POST", at + "/light/recording", {"level": level})
        if "tally" in binary:
            os.kill(light.pid, signal.SIGUSR1); time.sleep(0.2)
        cpu0 = cpu(light.pid)
        began = time.time()
        ask(OPEN + ".click()")
        shown = 0
        time.sleep(4)
        if "tally" in binary:
            os.kill(light.pid, signal.SIGUSR1); time.sleep(0.3)
        if level:
            raw = call("DELETE", at + "/light/recording")
            open(S + "/wiki/rec-" + tag + ".pprof", "wb").write(base64.b64decode(raw))
        shown = ask(SHOWN)
        print(json.dumps({"tag": tag, "rows": shown, "cpu_ms": round((cpu(light.pid) - cpu0) * 1000)}))
        call("DELETE", at)
    finally:
        light.terminate(); light.wait(); replay.terminate(); replay.wait()


def cpu(pid):
    out = subprocess.check_output(["ps", "-o", "cputime=", "-p", str(pid)], text=True).strip()
    m, s = out.rsplit(":", 1)
    return int(m.split(":")[-1]) * 60 + float(s)


if __name__ == "__main__":
    a = sys.argv
    run(a[1], a[2], record="record" in a, v8log=(S + "/wiki/v8-" + a[2] + ".log") if "v8log" in a else "")
