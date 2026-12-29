// Command look takes pictures of a light, one light and one dark, of a tab of its developer tools
// or of a page: go run ./tools/look -light dist/light -tab caches -clicks '#dt-cache-shaped' -out pictures.
// Nothing is compared: they are for a person to look at. The workflow of its name takes them on
// Linux and on Windows, where nobody of the studio has a screen.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// allowed is how long the pictures may take: a light that never answers ends the run.
const allowed = 3 * time.Minute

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
		if err := look(ctx, light, out, appearance, v); err != nil {
			return fmt.Errorf("%s: %w", appearance, err)
		}
	}

	return nil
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
