package app

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/pkg/script"
)

// lightsOwn is the source light's own script runs under, whose functions
// an entry's shares pass through to the page's.
const lightsOwn = "light:dom"

// sharesOf are the page's functions in what V8 sampled of an entry that
// took took, each with its share of the entry's samples, when it ran, and
// the shares of what it called in its own; light's own functions and
// V8's are passed through, their samples left as the part no function of
// the page took. name is the function of the largest share, to name the
// entry by; none when nothing was sampled.
func sharesOf(sampled script.Sampled, took time.Duration) ([]profiler.Share, string) {
	total := hitsUnder(sampled)
	if total == 0 {
		return nil, ""
	}
	shares := pageShares(&sampled, total, ranIn(&sampled, took))
	name := ""
	largest := 0.0
	for _, s := range shares {
		if s.Share > largest {
			name, largest = s.Name, s.Share
		}
	}
	return shares, name
}

// pageShares are the page's functions under node, each as a share of
// total, when it ran as ran says.
func pageShares(node *script.Sampled, total int, ran map[*script.Sampled][]profiler.Stretch) []profiler.Share {
	var shares []profiler.Share
	for i := range node.Children {
		c := &node.Children[i]
		if !pagesOwn(*c) {
			shares = append(shares, pageShares(c, total, ran)...)
			continue
		}
		own := hitsUnder(*c)
		if own == 0 {
			continue
		}
		shares = append(shares, profiler.Share{
			Name:     functionName(*c),
			Share:    float64(own) / float64(total),
			Ran:      ran[c],
			Children: pageShares(c, own, ran),
		})
	}
	return shares
}

// sample is one of V8's samples: when it was taken, and the functions on
// the stack, from the outermost.
type sample struct {
	at    time.Duration
	stack []*script.Sampled
}

// ranIn is when each function under root ran, in an entry that took took:
// each sample counts until the next, the last until the entry's end, and
// a function ran for each stretch of samples in a row it was on the stack
// of. None when the samples' times are not known.
func ranIn(root *script.Sampled, took time.Duration) map[*script.Sampled][]profiler.Stretch {
	var samples []sample
	var walk func(node *script.Sampled, stack []*script.Sampled)
	walk = func(node *script.Sampled, stack []*script.Sampled) {
		stack = append(stack, node)
		for _, at := range node.At {
			samples = append(samples, sample{at: at, stack: slices.Clone(stack)})
		}
		for i := range node.Children {
			walk(&node.Children[i], stack)
		}
	}
	walk(root, nil)
	if len(samples) == 0 {
		return nil
	}
	slices.SortStableFunc(samples, func(a, b sample) int { return cmp.Compare(a.at, b.at) })
	until := func(i int) time.Duration {
		if i+1 < len(samples) {
			return samples[i+1].at
		}
		return max(took, samples[i].at)
	}
	ran := map[*script.Sampled][]profiler.Stretch{}
	last := map[*script.Sampled]int{}
	for i, s := range samples {
		for _, fn := range s.stack {
			stretches := ran[fn]
			if previous, seen := last[fn]; seen && previous == i-1 {
				stretches[len(stretches)-1].Took = until(i) - stretches[len(stretches)-1].Begin
			} else {
				stretches = append(stretches, profiler.Stretch{Begin: s.at, Took: until(i) - s.at})
			}
			ran[fn] = stretches
			last[fn] = i
		}
	}
	return ran
}

// pagesOwn reports whether s is a function of the page's: not light's, and
// not one of V8's own, which name no source.
func pagesOwn(s script.Sampled) bool {
	return s.Source != "" && s.Source != lightsOwn
}

// hitsUnder is the samples taken in s and what it called.
func hitsUnder(s script.Sampled) int {
	hits := s.Hits
	for _, c := range s.Children {
		hits += hitsUnder(c)
	}
	return hits
}

// functionName is a sampled function as the frame view shows it: its
// name, the file it is in and the line.
func functionName(s script.Sampled) string {
	name := s.Name
	if name == "" {
		name = "(anonymous)"
	}
	return name + " · " + path.Base(s.Source) + ":" + strconv.Itoa(s.Line)
}
