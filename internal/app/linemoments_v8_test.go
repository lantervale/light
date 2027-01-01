//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

const moments = `<!DOCTYPE html><p id="out"></p><button id="b"></button><script>
	const told = [], b = document.getElementById("b");
	const then = (what) => Promise.resolve().then(() => told.push(what));
	const handle = (code) => b.setAttribute("onclick", code);
	</script>`

// What a promise settled meanwhile runs, it runs before the next line, and before another task, whatever the
// policy of the page: the engine holds its microtasks back while it compiles what light has it compile.
//
//nolint:lll // a script is one line of its table
func TestAPromiseRunsItsThenAtItsTimeRoundWhatLightCompiles(t *testing.T) {
	for name, c := range map[string]struct {
		lines []string
		want  string
	}{
		"a line":                     {[]string{`then("then"); told.push("line"); 1`}, "line,then"},
		"a line that throws":         {[]string{`then("then"); told.push("line"); throw 1`}, "line,then"},
		"a line that is no code":     {[]string{`then("then"), 1`, `this is no code`}, "then"},
		"a then of a then":           {[]string{`then("one").then(() => told.push("two")); told.push("line")`}, "line,one,two"},
		"a line that waits":          {[]string{`(async () => { told.push("a"); await 0; told.push("b"); })(); told.push("line")`}, "a,line,b"},
		"an attribute's code":        {[]string{`handle('then("then"); told.push("handler")'); b.click(); told.push("line")`}, "handler,line,then"},
		"an attribute's no code":     {[]string{`then("then"); handle("this is no code"); b.click(); told.push("line")`}, "line,then"},
		"compiled as a then runs":    {[]string{`handle('then("then"); told.push("handler")'); then("one").then(() => b.click()); told.push("line")`}, "line,one,handler,then"},
		"compiled, and not run":      {[]string{`then("then"); handle("1"); told.push(typeof b.onclick)`}, "function,then"},
		"compiled before its thrown": {[]string{`handle('then("then"); told.push("handler"); throw 1'); b.click(); told.push("line")`}, "handler,line,then"},
	} {
		for _, policy := range []string{"script-src 'unsafe-inline'", "script-src 'unsafe-inline' 'unsafe-eval'"} {
			t.Run(name+", "+policy, func(t *testing.T) {
				s := sentWith(t, policy, moments)
				rt := s.session().scripts.rt

				for _, line := range c.lines {
					_, _ = rt.Evaluate(line)
				}
				got, err := rt.Evaluate(`told.join()`)

				if want := `"` + c.want + `"`; err != nil || got != want {
					t.Errorf("told %s %v, want %s", got, err, want)
				}
			})
		}
	}
}
