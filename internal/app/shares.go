package app

import (
	"path"
	"strconv"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/pkg/script"
)

// lightsOwn is the source light's own script runs under, whose functions
// an entry's shares pass through to the page's.
const lightsOwn = "light:dom"

// sharesOf are the page's functions in what V8 sampled of an entry, each
// with its share of the entry's samples and the shares of what it called
// in its own; light's own functions and V8's are passed through, their
// samples left as the part no function of the page took. name is the
// function of the largest share, to name the entry by; none when nothing
// was sampled.
func sharesOf(sampled script.Sampled) ([]profiler.Share, string) {
	total := hitsUnder(sampled)
	if total == 0 {
		return nil, ""
	}
	shares := pageShares(sampled, total)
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
// total.
func pageShares(node script.Sampled, total int) []profiler.Share {
	var shares []profiler.Share
	for _, c := range node.Children {
		if !pagesOwn(c) {
			shares = append(shares, pageShares(c, total)...)
			continue
		}
		own := hitsUnder(c)
		if own == 0 {
			continue
		}
		shares = append(shares, profiler.Share{
			Name:     functionName(c),
			Share:    float64(own) / float64(total),
			Children: pageShares(c, own),
		})
	}
	return shares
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
