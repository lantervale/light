// Command parts measures what the twelve pages of tools/pages wait for once their HTML is read, for
// light#751: go run ./tools/parts -light .bench/light -runs 5. It is not for main.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/tools/internal/driver"
)

const apage = 90 * time.Second

func usual() []string {
	return []string{
		"https://github.com/lantervale/light",
		"https://github.com/golang/go",
		"https://en.wikipedia.org/wiki/World_War_II",
		"https://developer.mozilla.org/en-US/docs/Web/CSS/:is",
		"https://www.w3.org/TR/selectors-4/",
		"https://go.dev/",
		"https://news.ycombinator.com/",
		"https://www.rust-lang.org/",
		"https://react.dev/",
		"https://tailwindcss.com/",
		"https://getbootstrap.com/",
		"https://www.python.org/",
	}
}

func main() {
	light := flag.String("light", ".bench/light", "the light of this branch, built with the v8 tag")
	runs := flag.Int("runs", 5, "how many times each page is opened, each in a light of its own")
	flag.Parse()

	addresses := flag.Args()
	if len(addresses) == 0 {
		addresses = usual()
	}
	fmt.Println("| Page | HTML | waits | until the head's parts | the body's | the late ones | sooner with B | last part |")
	fmt.Println("|---|---|---|---|---|---|---|---|")
	for _, address := range addresses {
		var seen []web.Waited
		for range *runs {
			got, err := opened(*light, address)
			if err != nil {
				fmt.Fprintln(os.Stderr, "parts:", address, err)
				continue
			}
			seen = append(seen, got)
		}
		fmt.Println(row(address, seen))
	}
}

// opened is what address waited for in a new light with an empty cache.
func opened(light, address string) (web.Waited, error) {
	ctx, cancel := context.WithTimeout(context.Background(), apage)
	defer cancel()
	dir, err := os.MkdirTemp("", "light-parts-")
	if err != nil {
		return web.Waited{}, err
	}
	defer os.RemoveAll(dir)

	file := filepath.Join(dir, "parts.jsonl")
	if err = os.Setenv("LIGHT_PARTS", file); err != nil {
		return web.Waited{}, err
	}
	session, stop, err := driver.Launch(ctx, light, dir)
	if err != nil {
		return web.Waited{}, err
	}
	defer stop()
	if err = session.Navigate(ctx, address); err != nil {
		return web.Waited{}, err
	}

	return lastOf(file)
}

// lastOf is the last http page written to file: light's own start page comes before it.
func lastOf(file string) (web.Waited, error) {
	f, err := os.Open(file)
	if err != nil {
		return web.Waited{}, err
	}
	defer f.Close()

	var last web.Waited
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var page web.Waited
		if err = json.Unmarshal(lines.Bytes(), &page); err != nil {
			return web.Waited{}, err
		}
		if strings.HasPrefix(page.Page, "http") {
			last = page
		}
	}
	if last.Page == "" {
		return web.Waited{}, fmt.Errorf("no page in %s", file)
	}

	return last, lines.Err()
}

// until is when the last part of that place had come, 0 for none.
func until(page web.Waited, place string) float64 {
	latest := 0.0
	for _, part := range page.Parts {
		if part.Place == place {
			latest = max(latest, part.Ms)
		}
	}

	return latest
}

// sooner is how much earlier the page could be painted if only the head's parts held it.
func sooner(page web.Waited) float64 {
	head := until(page, web.InHead)
	all := max(head, until(page, web.InBody), until(page, web.Late))

	return all - head
}

func middle(pages []web.Waited, of func(web.Waited) float64) float64 {
	all := make([]float64, len(pages))
	for i, page := range pages {
		all[i] = of(page)
	}
	slices.Sort(all)

	return all[len(all)/2]
}

func lastPart(page web.Waited) string {
	if len(page.Parts) == 0 {
		return "none"
	}
	last := slices.MaxFunc(page.Parts, func(a, b web.Part) int { return int(a.Ms*1000) - int(b.Ms*1000) })
	name := last.Address
	if len(name) > 60 {
		name = "…" + name[len(name)-60:]
	}

	return last.Place + " " + name
}

func row(address string, pages []web.Waited) string {
	if len(pages) == 0 {
		return fmt.Sprintf("| %s | not reached | | | | | | |", address)
	}
	place := func(name string) func(web.Waited) float64 {
		return func(page web.Waited) float64 { return until(page, name) }
	}

	return fmt.Sprintf("| %s (%d) | %.0f | %.0f | %.0f | %.0f | %.0f | **%.0f** | %s |",
		strings.TrimPrefix(address, "https://"),
		len(pages),
		middle(pages, func(page web.Waited) float64 { return page.HTMLMs }),
		middle(pages, func(page web.Waited) float64 { return page.WaitMs }),
		middle(pages, place(web.InHead)),
		middle(pages, place(web.InBody)),
		middle(pages, place(web.Late)),
		middle(pages, sooner),
		lastPart(pages[len(pages)-1]),
	)
}
