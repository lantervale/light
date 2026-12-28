//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const fieldsPage = `<form id="f" action="/sent" method="post">
	<input id="first" name="q">
	<input id="second" name="action" value="save">
	<input id="third" name="id" value="7">
	<button id="fourth" name="submit">send</button>
	<input type="image" id="picked" name="picked">
	<img id="shown" name="logo">
</form>
<script>
	const form = document.getElementById("f");
	const at = (id) => document.getElementById(id);
	const own = (name) => Object.getOwnPropertyDescriptor(form, name);
	const strictly = (body) => {
		try { new Function("form", '"use strict";' + body)(form); return "taken"; } catch (error) { return error.name; }
	};
	const added = (name) => {
		const field = document.createElement("input");
		field.name = name;
		form.append(field);
		return field;
	};
</script>`

//nolint:lll // a script is one line of its table
func TestAFormAnswersByItsFields(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"by number":                            {`[form[0] === at("first"), form[3] === at("fourth"), form[4], form[-1]].join()`, "true,true,,"},
		"by the number of one, told apart":     {`JSON.stringify([own(0).writable, own(0).enumerable, own(0).configurable, 0 in form, 4 in form])`, "[false,true,true,true,false]"},
		"a number is not written":              {`form[0] = 5; [form[0] === at("first"), strictly("form[0] = 5"), strictly("form[9] = 5")].join()`, "true,TypeError,TypeError"},
		"a number is not taken away":           {`[strictly("delete form[0]"), strictly("delete form[9]"), form[0] === at("first")].join()`, "TypeError,taken,true"},
		"its names, all of them":               {`Object.getOwnPropertyNames(form).join()`, "0,1,2,3,first,q,second,action,third,id,fourth,submit,shown,logo"},
		"its keys are numbers":                 {`Object.keys(form).join()`, "0,1,2,3"},
		"before what a form has itself":        {`[form.action === at("second"), form.submit === at("fourth"), form.id === at("third")].join()`, "true,true,true"},
		"but not before what any node has":     {`added("nodeType"); form.nodeType`, "1"},
		"a name told apart":                    {`JSON.stringify([own("q").value === at("first"), own("q").writable, own("q").enumerable, own("q").configurable])`, "[true,false,false,true]"},
		"a name is not written":                {`form.q = 5; [form.q === at("first"), strictly("form.q = 5"), strictly("Object.defineProperty(form, 'q', { value: 5 })")].join()`, "true,TypeError,TypeError"},
		"a name is not taken away":             {`[strictly("delete form.q"), form.q === at("first")].join()`, "TypeError,true"},
		"after what a script set before":       {`form.late = 5; const field = added("late"); const before = form.late; delete form.late; [before, form.late === field].join()`, "5,true"},
		"after what a script fixed before":     {`Object.defineProperty(form, "late", { value: 5 }); added("late"); [form.late, strictly("delete form.late")].join()`, "5,TypeError"},
		"a picture by its name":                {`[form.logo === at("shown"), form.shown === at("shown")].join()`, "true,true"},
		"several pictures of a name":           {`form.append(at("shown").cloneNode()); [form.logo instanceof RadioNodeList, form.logo.length].join()`, "true,2"},
		"no image button":                      {`[form.picked, "picked" in form].join()`, ",false"},
		"several of a name":                    {`const field = added("q"); [form.q instanceof RadioNodeList, form.q.length, form.q[1] === field, form.q === form.q].join()`, "true,2,true,true"},
		"by the names a field had":             {`const field = added("was"); form.was; field.name = "is"; const found = [form.was === field, form.is === field]; field.remove(); [...found, form.was, form.is].join()`, "true,true,,"},
		"not by a name never asked":            {`const field = added("was"); field.name = "is"; [form.was, form.is === field].join()`, ",true"},
		"a name it had, another field has now": {`const old = added("was"); form.was; old.name = "is"; const field = added("was"); form.was === field`, "true"},
		"no list methods":                      {`["item" in form, "namedItem" in form].join()`, "false,false"},
		"a property a field hides is written":  {`[strictly("form.action = '/there'; form.id = 'g'; Object.assign(form, { target: '_top' })"), form.getAttribute("action"), form.getAttribute("id"), form.action === at("second")].join()`, "taken,/there,g,true"},
		"before what light never reads":        {`["prefix", "before", "slot", "part", "children"].map((name) => { const field = added(name); return form[name] === field; }).join()`, "true,true,true,true,true"},
		"a property is still written":          {`document.body.append(Object.assign(document.createElement("form"), { action: "/there" })); document.forms[1].getAttribute("action")`, "/there"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, run(t, fieldsPage).eval(c.script))
		})
	}
}

// What light itself does with a form is not the field's to change.
func TestAFieldsNameHidesNothingFromLight(t *testing.T) {
	s := run(t, `<form id="f"><input name="noValidate"><input name="elements" value="kept"><input name="length">
		<input name="reset"><input name="requestSubmit"><input name="prefix"><input name="style"><input name="need" required>
		<button id="again" type="reset">again</button><button id="send">send</button></form>
		<script>const form = document.getElementById("f"); const heard = [];
		for (const kind of ["submit", "reset", "invalid"]) {
			form.addEventListener(kind, (event) => { heard.push(kind); event.preventDefault(); }, true);
		}</script>`)

	s.eval(`document.getElementById("again").click(); document.getElementById("send").click()`)
	assert.Equal(t, "reset,invalid", s.eval(`heard.join()`))

	s.eval(`form.need.value = "given"; document.getElementById("send").click()`)
	assert.Equal(t, "reset,invalid,submit", s.eval(`heard.join()`))
	assert.Equal(t, "kept", s.eval(`new FormData(form).get("elements")`))
	assert.Equal(t, "true", s.eval(`HTMLFormElement.prototype.checkValidity.call(form)`))
	assert.Equal(t, "form,FORM,2px", s.eval(`form.setAttribute("style", "margin-top: 2px");
		[document.evaluate("name(//form)", document, null, XPathResult.STRING_TYPE).stringValue, form.tagName,
			form.attributeStyleMap.get("margin-top")].join()`))
}

func TestAFormIsOneObject(t *testing.T) {
	s := run(t, fieldsPage)

	assert.Equal(t, "true,true,true,true,true", s.eval(`
		const heard = [];
		form.addEventListener("ping", function (event) { heard.push(this === form, event.target === form); });
		form.dispatchEvent(new Event("ping"));
		[...heard, form instanceof HTMLFormElement, at("first").form === form, document.forms[0] === form].join()`))
	assert.Equal(t, "true", s.eval(`form.cloneNode(true) instanceof HTMLFormElement`))
}
