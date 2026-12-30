// Command pages compares how real pages are laid out in two lights, the last release and the one that
// is to follow it: go run ./tools/pages -against RELEASE -light dist/light [address...]. The pages are
// live, so nothing of them is kept, and one that could not be reached is named.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

// allowed is how long all the pages may take.
const allowed = 20 * time.Minute

// usual are the pages compared where none is given: some very long, some of large sites whose sheets
// are built by tools.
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
	light := flag.String("light", "dist/light", "the light to look at, built with the v8 tag")
	against := flag.String("against", "", "the light it is compared with: that of the last release")
	flag.Parse()

	addresses := flag.Args()
	if len(addresses) == 0 {
		addresses = usual()
	}
	if err := run(*light, *against, addresses); err != nil {
		fmt.Fprintln(os.Stderr, "pages:", err)
		os.Exit(1)
	}
}

func run(light, against string, addresses []string) error {
	if against == "" {
		return errors.New("-against names no light to compare with")
	}
	ctx, cancel := context.WithTimeout(context.Background(), allowed)
	defer cancel()

	before, stopBefore, err := opened(ctx, against)
	if err != nil {
		return err
	}
	defer stopBefore()
	after, stopAfter, err := opened(ctx, light)
	if err != nil {
		return err
	}
	defer stopAfter()

	rows := make([]row, len(addresses))
	for i, address := range addresses {
		rows[i] = compared(ctx, before, after, address)
		fmt.Fprintf(os.Stderr, "pages: %s %s\n", address, rows[i].verdict())
	}
	fmt.Fprint(os.Stdout, table(rows))

	return failure(rows)
}
