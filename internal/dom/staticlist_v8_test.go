//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

const threeItems = `<!DOCTYPE html><body><i id="a"></i><i id="b"></i><i id="c"></i></body>`

func TestAStaticListAnswersAsTheStandardSays(t *testing.T) {
	const setup = `
		"use strict";
		const list = document.querySelectorAll("i");
		const thrown = (fn) => {
			try {
				fn();
				return "none";
			} catch (e) {
				return e.name;
			}
		};
	`

	for _, c := range []struct{ name, script, want string }{
		{
			"its items are read by index",
			`return [list[0].id, list["2"].id, list[3], list[-1], list["01"], list.a].join()`,
			"a,c,,,,",
		},
		{
			"it has the indexes of its items",
			`return [0 in list, 2 in list, 3 in list, "01" in list, "length" in list].join()`,
			"true,true,false,false,true",
		},
		{
			"its own keys are its indexes, then what the page put on it",
			`list.mine = 1; return Reflect.ownKeys(list).join()`,
			"0,1,2,mine",
		},
		{
			"an item is described as read only",
			`const d = Object.getOwnPropertyDescriptor(list, "1");
			return [d.value.id, d.writable, d.enumerable, d.configurable].join()`,
			"b,false,true,true",
		},
		{
			"no index is written, defined or deleted",
			`return [
				thrown(() => { list[0] = 1; }),
				thrown(() => { list[3] = 1; }),
				thrown(() => Object.defineProperty(list, "0", { value: 1 })),
				thrown(() => Object.defineProperty(list, "3", { value: 1 })),
				thrown(() => { delete list[0]; }),
				delete list[3],
				list[0].id,
				list[3],
				list.length,
			].join()`,
			"TypeError,TypeError,TypeError,TypeError,TypeError,true,a,,3",
		},
		{
			"what inherits from it sets no index the list has",
			`const heir = Object.create(list);
			heir[3] = "far";
			return [thrown(() => { heir[0] = "no"; }), heir[0].id, heir[3], list[3]].join()`,
			"TypeError,a,far,",
		},
		{
			"it does not follow the tree",
			`document.getElementById("b").remove();
			document.body.append(document.createElement("i"));
			return [list.length, list[1].id, list[3]].join()`,
			"3,b,",
		},
		{
			"a length of the page's own hides the list's",
			`Object.defineProperty(list, "length", { get() { return 1; } });
			return [list.length, Array.prototype.indexOf.call(list, list[2]), list[2].id].join()`,
			"1,-1,c",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, threeItems)

			if got := s.eval(`(() => {` + setup + c.script + `})()`); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

// BenchmarkAnItemOfAStaticList is a page's script reading a static list
// by index. It reports the CPU time of one read.
func BenchmarkAnItemOfAStaticList(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	markup := strings.Repeat("<i></i>", 100)
	page := loader.Local(address, markup, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()

	source := `(() => {
		const list = document.querySelectorAll("i");
		for (let i = 0; i < ` + strconv.Itoa(b.N) + `; i++) list[i % 100];
	})()`

	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	b.StopTimer()
	used := cpu() - began

	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}
