package dom

import (
	"strings"

	"github.com/lantervale/ember/ui"
)

// The physical sides of a box.
const (
	sideTop    = "top"
	sideRight  = "right"
	sideBottom = "bottom"
	sideLeft   = "left"
)

// flowSides are the physical sides a writing mode and a direction put
// the block start, block end, inline start and inline end on.
type flowSides struct {
	blockStart, blockEnd, inlineStart, inlineEnd string
}

// sidesOf are the physical sides of the logical ones, as CSS Writing
// Modes places them.
func sidesOf(writingMode, direction string) flowSides {
	rtl := direction == "rtl"
	sides := flowSides{blockStart: sideTop, blockEnd: sideBottom, inlineStart: sideLeft, inlineEnd: sideRight}

	switch writingMode {
	case "vertical-rl", "sideways-rl":
		sides = flowSides{blockStart: sideRight, blockEnd: sideLeft, inlineStart: sideTop, inlineEnd: sideBottom}
	case "vertical-lr":
		sides = flowSides{blockStart: sideLeft, blockEnd: sideRight, inlineStart: sideTop, inlineEnd: sideBottom}
	case "sideways-lr":
		sides = flowSides{blockStart: sideLeft, blockEnd: sideRight, inlineStart: sideBottom, inlineEnd: sideTop}
	}
	if rtl {
		sides.inlineStart, sides.inlineEnd = sides.inlineEnd, sides.inlineStart
	}

	return sides
}

// side is the physical side of one logical side's name.
func (s flowSides) side(logical string) string {
	switch logical {
	case "block-start":
		return s.blockStart
	case "block-end":
		return s.blockEnd
	case "inline-start":
		return s.inlineStart
	default:
		return s.inlineEnd
	}
}

// vertical reports a writing mode whose lines run top to bottom, where
// the block axis is horizontal.
func vertical(writingMode string) bool {
	return writingMode != "" && writingMode != "horizontal-tb"
}

// logicalSides are the logical sides a longhand may name, longest
// first so that block-start is not read as block.
//
//nolint:gochecknoglobals // a constant list
var logicalSides = []string{"block-start", "block-end", "inline-start", "inline-end"}

// physicalName is the physical longhand a logical one computes as, the
// name itself for one that is not logical: margin-block-start is
// margin-top in horizontal writing, inline-size its width.
func physicalName(name, writingMode, direction string) string {
	sides := sidesOf(writingMode, direction)

	for _, logical := range logicalSides {
		for _, prefix := range []string{"margin-", "padding-", "inset-", "border-", "scroll-margin-", "scroll-padding-"} {
			rest, ok := strings.CutPrefix(name, prefix+logical)
			if !ok {
				continue
			}
			if prefix == "inset-" {
				return sides.side(logical) + rest
			}
			return prefix + sides.side(logical) + rest
		}
	}
	if corner, ok := physicalCorner(name, sides); ok {
		return corner
	}

	return physicalSize(name, vertical(writingMode))
}

// physicalCorner is the border radius of the corner a logical one
// names, border-start-end-radius being the block start's and the inline
// end's.
func physicalCorner(name string, sides flowSides) (string, bool) {
	corner, ok := strings.CutPrefix(name, "border-")
	if !ok {
		return "", false
	}
	corner, ok = strings.CutSuffix(corner, "-radius")
	if !ok {
		return "", false
	}
	block, inline, ok := strings.Cut(corner, "-")
	if !ok || (block != "start" && block != "end") || (inline != "start" && inline != "end") {
		return "", false
	}

	vertical := sides.side("block-" + block)
	horizontal := sides.side("inline-" + inline)
	if vertical == sideLeft || vertical == sideRight {
		vertical, horizontal = horizontal, vertical
	}

	return "border-" + vertical + "-" + horizontal + "-radius", true
}

// physicalSize is the width or height a logical size names: the block
// size is the height in horizontal writing, the width in vertical.
func physicalSize(name string, vertical bool) string {
	for _, prefix := range []string{"", "min-", "max-", "contain-intrinsic-"} {
		axis, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		switch axis {
		case "block-size":
			if vertical {
				return prefix + "width"
			}
			return prefix + "height"
		case "inline-size":
			if vertical {
				return prefix + "height"
			}
			return prefix + "width"
		}
	}

	return name
}

// physical is the physical longhand n computes a logical one as, by its
// own writing mode and direction.
func (r *Runtime) physical(n *ui.Node, name string) string {
	writingMode, _ := r.doc.ComputedValue(n, "writing-mode")
	direction, _ := r.doc.ComputedValue(n, "direction")

	return physicalName(name, writingMode, direction)
}
