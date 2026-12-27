//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/web"
)

const signup = `<form id="form" method="post" action="/join"><input id="who" name="who" value="Ada">
	<button id="go" name="by" value="go"></button><input type="image" id="map" name="at"></form>`

func TestAPageHasItsSayInWhatItsFormSends(t *testing.T) {
	const to = "https://site.test/join application/x-www-form-urlencoded "
	const adds = `form.onformdata = (e) => { e.formData.append("more", "a b"); e.formData.delete("by") };`
	for _, c := range []struct {
		name, script string
		do           func(s *scripted)
		want         []string
	}{
		{"by a script", adds + `form.submit()`, func(*scripted) {}, []string{"script " + to + "who=Ada&more=a+b"}},
		{"by its button", adds, func(s *scripted) { s.press("go") }, []string{to + "who=Ada&more=a+b"}},
		{"by Enter", adds, func(s *scripted) {
			s.page.Tree.Heard(s.byID("who"), "submit", dom.Keys{})
			s.rt.Frame()
		}, []string{to + "who=Ada&more=a+b"}},
		{"sent again from its own formdata", `form.onformdata = () => form.submit(); form.submit()`, func(*scripted) {},
			[]string{"script " + to + "who=Ada"}},
		{"sent again from its own submit", `form.onsubmit = () => form.requestSubmit(); form.requestSubmit(go)`,
			func(*scripted) {}, []string{"script " + to + "who=Ada&by=go"}},
		{"taken out of the page meanwhile", `form.onformdata = () => form.remove(); form.submit()`, func(*scripted) {}, nil},
		{"never in the page", `form.remove(); form.submit()`, func(*scripted) {}, nil},
		{"with a field it asks for left empty", `form.who.required = true; form.who.value = ""; form.requestSubmit()`,
			func(*scripted) {}, nil},
		{"with one, unchecked", `form.who.required = form.noValidate = true; form.who.value = ""; form.requestSubmit()`,
			func(*scripted) {}, []string{"script " + to + "who="}},
		{"by a script as its button is clicked", `go.onclick = () => { form.who.value = "first"; form.submit();
			form.who.value = "last"; }; go.click()`, func(*scripted) {}, []string{"script " + to + "who=last&by=go"}},
		{"by a script as a click it prevents is told", `go.onclick = () => { form.submit(); form.action = "/late";
			return false; }; go.click()`, func(*scripted) {}, []string{"script " + to + "who=Ada"}},
		{"by a script as its reader clicks its button", `go.onclick = () => form.submit()`, func(s *scripted) {
			s.press("go")
			s.rt.Frame()
		}, []string{to + "who=Ada&by=go"}},
		{"by a script as its reader's click is prevented", `go.onclick = () => { form.submit(); return false; }`,
			func(s *scripted) {
				s.press("go")
				s.rt.Frame()
			}, []string{"script " + to + "who=Ada"}},
		{"by a script, twice", `form.submit(); form.submit()`, func(*scripted) {},
			[]string{"script " + to + "who=Ada", "script " + to + "who=Ada"}},
		{"by a click on its image", `map.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true }))`,
			func(*scripted) {}, []string{"script " + to + "who=Ada&at.x=0&at.y=0"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, signup+`<script>const map = document.getElementById("map");`+c.script+`</script>`)
			c.do(s)
			if !slices.Equal(s.posted, c.want) {
				t.Errorf("the tab was sent %q, want %q; the console says %s", s.posted, c.want, s.said())
			}
		})
	}
}

func TestAFormSendsTheFilesAScriptGaveIt(t *testing.T) {
	s := run(t, `<form id="form" method="post" action="/join" enctype="multipart/form-data">
		<input id="who" name="who" value="Ada"><input type="file" id="doc" name="doc"></form><script>
		const held = new DataTransfer();
		held.items.add(new File(["one"], "a\"b.txt", { type: "text/plain" }));
		held.items.add(new File([new Uint8Array([0, 255])], "raw"));
		doc.files = held.files;
		const shown = [doc.files.length, doc.files[1].name, doc.value, held.types.join()].join();
		form.submit();</script>`)

	if got := s.eval(`shown`); got != `2,raw,C:\fakepath\a"b.txt,Files` {
		t.Errorf("the field says it holds %s", got)
	}

	sent := strings.Join(s.posted, "|")
	boundary := regexp.MustCompile(`----lightFormBoundary\w+`).FindString(sent)
	sent = strings.ReplaceAll(sent, boundary, "B")
	want := "script https://site.test/join multipart/form-data; boundary=B " +
		"--B\r\nContent-Disposition: form-data; name=\"who\"\r\n\r\nAda\r\n" +
		"--B\r\nContent-Disposition: form-data; name=\"doc\"; filename=\"a%22b.txt\"\r\n" +
		"Content-Type: text/plain\r\n\r\none\r\n" +
		"--B\r\nContent-Disposition: form-data; name=\"doc\"; filename=\"raw\"\r\n" +
		"Content-Type: application/octet-stream\r\n\r\n\x00\xff\r\n--B--\r\n"
	if boundary == "" || sent != want {
		t.Errorf("the tab was sent %q, want %q", sent, want)
	}

	if got := s.eval(`form.reset(); doc.files.length + doc.value`); got != "0" {
		t.Errorf("the field holds %s once its form is reset", got)
	}
}

func TestAFormDataHoldsWhatAFormSends(t *testing.T) {
	s := run(t, `<form id="form"><input name="a" value="1"><fieldset disabled><input name="off" value="2"></fieldset>
		<input type="checkbox" name="box" checked><input type="hidden" name="_charset_"><input type="file" name="doc">
		<datalist><input name="listed" value="3"></datalist><select name="pick"><option disabled selected>none</select>
		<div dir="rtl"><input name="said" value="s" dirname="said.dir"></div>
		<button id="by" name="by" value="b"></button><button id="plain" type="button" name="p"></button></form>
		<form id="other"></form><script>
		const list = (...given) => [...new FormData(...given)].map(([name, value]) =>
			name + "=" + (value instanceof File ? "file " + value.name + value.size : value)).join("&");
		const nested = () => {
			let inner;
			form.onformdata = () => { inner = thrown(form); };
			list(form);
			return inner;
		};
		const lone = () => {
			const data = new FormData();
			data.append("\ud800", "\udc00");
			return data.get("\ufffd");
		};
		const thrown = (...given) => { try { return list(...given); } catch (e) { return e.name; } };
		</script>`)
	const all = "a=1&box=on&_charset_=UTF-8&doc=file 0&said=s&said.dir=rtl"
	for script, want := range map[string]string{
		`list(form)`:            all,
		`list(form, by)`:        all + "&by=b",
		`list()`:                "",
		`thrown(form, plain)`:   "TypeError",
		`thrown(other, by)`:     "NotFoundError",
		`thrown(null)`:          "TypeError",
		`thrown(document.body)`: "TypeError",
		`nested()`:              "InvalidStateError",
		`lone()`:                "\ufffd",
	} {
		if got := s.eval(script); got != want {
			t.Errorf("%s is %q, want %q", script, got, want)
		}
	}
}

func TestAButtonWithACommandSendsNoFormUnlessItsTypeSaysSo(t *testing.T) {
	for attrs, sends := range map[string]bool{
		``:                               true,
		`type="nope"`:                    true,
		`command="show-popover"`:         false,
		`type="nope" commandfor="x"`:     false,
		`type="Submit" command="--mine"`: true,
		`type="button"`:                  false,
	} {
		for _, reader := range []bool{true, false} {
			s := run(t, `<form id="form" method="post" action="/join"></form><button id="go" form="form" `+attrs+`></button>`)
			if form := web.SubmittedBy(s.byID("go")); !reader {
				s.eval(`go.click()`)
			} else if form != nil {
				s.press("go")
			}

			want := map[bool]string{true: "submit", false: "button"}[sends]
			if got := s.eval(`go.type`); got != want || (len(s.posted) == 1) != sends {
				t.Errorf("a button with %q is of type %s and sent %q, by its reader: %v", attrs, got, s.posted, reader)
			}
		}
	}
}
