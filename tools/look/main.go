// Command look takes pictures of a light, one light and one dark, of a tab of its developer tools
// or of a page: go run ./tools/look -light dist/light -tab caches -clicks '#dt-cache-shaped' -out pictures.
// Nothing is compared: they are for a person to look at. The workflow of its name takes them on
// Linux and on Windows, where nobody of the studio has a screen.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"
)

// allowed is how long the pictures may take: a light that never answers ends the run.
const allowed = 6 * time.Minute

func main() {
	light := flag.String("light", "dist/light", "the light to look at, built with the v8 tag")
	out := flag.String("out", "pictures", "the folder the pictures go to")
	page := flag.String("page", "", "the address to open (a page of the tool's own when empty)")
	tab := flag.String("tab", "", "the tab of the developer tools to open: caches, network (none when empty)")
	height := flag.Int("height", 440, "how high the developer tools are, in points")
	clicks := flag.String("clicks", "", "what to click in light's window then: CSS selectors, a semicolon between two")
	rest := flag.Duration("rest", time.Second, "how long to wait before the picture")
	flag.Parse()

	v := view{
		address: *page,
		tab:     *tab,
		height:  *height,
		clicks:  selectors(*clicks),
		rest:    *rest,
	}
	if err := run(*light, *out, v); err != nil {
		fmt.Fprintln(os.Stderr, "look:", err)
		os.Exit(1)
	}
}

func run(light, out string, v view) error {
	ctx, cancel := context.WithTimeout(context.Background(), allowed)
	defer cancel()

	if err := os.MkdirAll(out, 0o750); err != nil {
		return err
	}
	if v.address == "" {
		address, err := served(ctx)
		if err != nil {
			return err
		}
		v.address = address
	}
	for _, appearance := range appearances() {
		taken := tried(triesOn(runtime.GOOS), os.Stderr, func() error {
			return look(ctx, light, out, appearance, v)
		})
		if taken != nil {
			return fmt.Errorf("%s: %w", appearance, taken)
		}
	}

	return nil
}

// windowsTries is how often a picture is tried on Windows, where three of the first five got no answer.
const windowsTries = 6

// triesOn is how often a picture is tried on a system. On Windows a software adapter often never
// answers for the picture it drew (lantervale/ember#1337), and does the next time.
func triesOn(system string) int {
	if system == "windows" {
		return windowsTries
	}

	return 1
}

// tried runs take until it ends well, so many times at most, and says in log when it has to again.
func tried(times int, log io.Writer, take func() error) error {
	err := take()
	for again := 1; err != nil && again < times; again++ {
		_, _ = fmt.Fprintf(log, "look: no picture, trying again: %v\n", err)
		err = take()
	}

	return err
}

// selectors are those of a list, a semicolon between two.
func selectors(list string) []string {
	var all []string
	for selector := range strings.SplitSeq(list, ";") {
		if selector = strings.TrimSpace(selector); selector != "" {
			all = append(all, selector)
		}
	}

	return all
}
