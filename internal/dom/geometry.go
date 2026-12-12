package dom

import (
	"errors"
	"math"
	"regexp"
	"strings"
)

var errNotATransformList = errors.New("SyntaxError: the string is not a transform list a matrix can take")

// transformStep is one function of a transform list, by its name in
// lower case, its arguments in px, deg or plain numbers. A perspective
// of none has no argument.
type transformStep struct {
	Name string    `json:"name"`
	Args []float64 `json:"args"`
}

// transformList is what a DOMMatrix is made of a string: its steps, and
// whether none of them is a 3D function.
type transformList struct {
	Steps []transformStep `json:"steps"`
	Flat  bool            `json:"flat"`
}

// transformShape is what a transform function takes: one letter per
// argument, n a number, p a number or a percentage, l a length and a
// an angle, the first least of them required.
type transformShape struct {
	kinds string
	least int
	flat  bool
}

//nolint:gochecknoglobals // a constant table
var transformShapes = map[string]transformShape{
	"matrix":      {kinds: "nnnnnn", least: 6, flat: true},
	"matrix3d":    {kinds: strings.Repeat("n", 16), least: 16},
	"translate":   {kinds: "ll", least: 1, flat: true},
	"translatex":  {kinds: "l", least: 1, flat: true},
	"translatey":  {kinds: "l", least: 1, flat: true},
	"translatez":  {kinds: "l", least: 1},
	"translate3d": {kinds: "lll", least: 3},
	"scale":       {kinds: "pp", least: 1, flat: true},
	"scalex":      {kinds: "p", least: 1, flat: true},
	"scaley":      {kinds: "p", least: 1, flat: true},
	"scalez":      {kinds: "p", least: 1},
	"scale3d":     {kinds: "ppp", least: 3},
	"rotate":      {kinds: "a", least: 1, flat: true},
	"rotatex":     {kinds: "a", least: 1},
	"rotatey":     {kinds: "a", least: 1},
	"rotatez":     {kinds: "a", least: 1},
	"rotate3d":    {kinds: "nnna", least: 4},
	"skew":        {kinds: "aa", least: 1, flat: true},
	"skewx":       {kinds: "a", least: 1, flat: true},
	"skewy":       {kinds: "a", least: 1, flat: true},
	"perspective": {kinds: "l", least: 1},
}

var cssComment = regexp.MustCompile(`/\*[\s\S]*?\*/`)

// geometryOps are the operations the geometry interfaces need light
// for.
func (r *Runtime) geometryOps() {
	r.ops["transformList"] = transformMatrix
}

// transformMatrix answers new DOMMatrix(text): the steps of the
// transform list text, for the page to multiply.
func transformMatrix(a arguments) (any, error) {
	list, err := readTransformList(a.text(0))
	if err != nil {
		return nil, err
	}

	return list, nil
}

// readTransformList reads text as a <transform-list> or none, its
// lengths absolute: a matrix has no element to resolve an em, a
// percentage or a viewport unit against.
func readTransformList(text string) (transformList, error) {
	uncommented := cssComment.ReplaceAllString(text, " ")
	trimmed := strings.Trim(uncommented, " \t\n\r\f")
	list := transformList{Steps: []transformStep{}, Flat: true}
	if strings.EqualFold(trimmed, "none") {
		return list, nil
	}
	if trimmed == "" {
		return list, errNotATransformList
	}

	p := &calcParser{src: trimmed}
	for {
		p.space()
		if p.at == len(p.src) {
			break
		}
		step, flat, err := readTransformStep(p)
		if err != nil {
			return list, err
		}
		list.Steps = append(list.Steps, step)
		list.Flat = list.Flat && flat
	}

	return list, nil
}

// readTransformStep reads one transform function from where p is, and
// whether it is a 2D one.
func readTransformStep(p *calcParser) (transformStep, bool, error) {
	name := p.name()
	shape, known := transformShapes[name]
	opens := p.at < len(p.src) && p.src[p.at] == '('
	if !known || !opens {
		return transformStep{}, false, errNotATransformList
	}
	p.at++

	step := transformStep{Name: name, Args: []float64{}}
	if name == "perspective" && readNone(p) {
		return step, shape.flat, nil
	}
	for {
		if len(step.Args) == len(shape.kinds) {
			return step, false, errNotATransformList
		}
		kind := shape.kinds[len(step.Args)]
		arg, err := readTransformArgument(p, kind)
		if err != nil {
			return step, false, err
		}
		step.Args = append(step.Args, arg)
		if p.eat(')') {
			break
		}
		if !p.eat(',') {
			return step, false, errNotATransformList
		}
	}
	if len(step.Args) < shape.least {
		return step, false, errNotATransformList
	}

	return step, shape.flat, nil
}

// readNone reads "none)" from where p is, and leaves p where it was if
// it is not there.
func readNone(p *calcParser) bool {
	save := p.at
	word := p.name()
	if word == "none" && p.eat(')') {
		return true
	}
	p.at = save

	return false
}

// readTransformArgument reads one argument of the kind a transformShape
// names, as a number in px, deg or none: a length or an angle may be a
// bare 0.
func readTransformArgument(p *calcParser, kind byte) (float64, error) {
	q, err := p.sum()
	if err != nil || math.IsInf(q.v, 0) || math.IsNaN(q.v) {
		return 0, errNotATransformList
	}
	bareZero := q.unit == "" && q.v == 0

	switch {
	case kind == 'n' && q.unit == "":
		return q.v, nil
	case kind == 'p' && q.unit == "":
		return q.v, nil
	case kind == 'p' && q.unit == "%":
		return q.v / 100, nil
	case kind == 'l' && (q.unit == unitPx || bareZero):
		return q.v, nil
	case kind == 'a' && (q.unit == unitDeg || bareZero):
		return q.v, nil
	}

	return 0, errNotATransformList
}
