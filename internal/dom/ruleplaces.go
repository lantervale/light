package dom

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

// ruleKind is what a rule is for the order that a sheet keeps its rules in: @import, then
// @namespace, then all others. Those @layer without a block that come before an @import or an
// @namespace open the sheet, and are apart from that order.
type ruleKind int

const (
	otherRule ruleKind = iota
	importRule
	namespaceRule
	layerStatement
)

var atName = regexp.MustCompile(`^@[a-zA-Z-]+`)

func kindOfRule(text string) ruleKind {
	text = strings.TrimSpace(text)
	switch strings.ToLower(atName.FindString(text)) {
	case "@import":
		return importRule
	case "@namespace":
		return namespaceRule
	case "@charset":
		return layerStatement
	case "@layer":
		if !strings.Contains(text, "{") {
			return layerStatement
		}
	}

	return otherRule
}

// ended is a rule without a block with the ; that a script may leave out.
func ended(text string) string {
	if kindOfRule(text) == otherRule || strings.HasSuffix(strings.TrimSpace(text), ";") {
		return text
	}

	return text + ";"
}

func declares(kind ruleKind) bool { return kind == importRule || kind == namespaceRule }

var (
	errRulePlace  = errors.New("HierarchyRequestError: the rule cannot stand at that place of the sheet")
	errNamespaced = errors.New("InvalidStateError: the sheet holds rules that its @namespace rules were read with")
)

// mayStand tells whether the rule that was just put at a place of a sheet may stand there. One put
// at the end, as scripts add them one after the other, costs no look at those before it.
func mayStand(has *ui.Sheet, at int) error {
	kind := kindOfRule(has.Rule(at))
	if kind == otherRule {
		if declaredFrom(has, at+1) {
			return errRulePlace
		}

		return nil
	}

	kinds := kindsOf(has.Rules())
	others := slices.Delete(slices.Clone(kinds), at, at+1)
	opening := openingOf(others)
	before, after := others[min(at, opening):at], others[at:]

	switch {
	case kind == namespaceRule:
		imported := slices.Contains(after, importRule)
		if at < opening || imported || !onlyDeclares(others) {
			return errNamespaced
		}
	case kind == importRule:
		stray := slices.ContainsFunc(before, func(k ruleKind) bool { return k != importRule })
		if at < opening || stray {
			return errRulePlace
		}
	case at > opening && slices.ContainsFunc(after, declares):
		return errRulePlace
	}

	return nil
}

// mayLeave tells whether a rule may be taken out of a sheet.
func mayLeave(has *ui.Sheet, at int) error {
	if kindOfRule(has.Rule(at)) == namespaceRule && !onlyDeclares(kindsOf(has.Rules())) {
		return errNamespaced
	}

	return nil
}

// declaredFrom reports whether an @import or an @namespace stands in a sheet from a place on.
func declaredFrom(has *ui.Sheet, at int) bool {
	kind := kindOfRule(has.Rule(at))
	for ; kind == layerStatement; at++ {
		kind = kindOfRule(has.Rule(at + 1))
	}

	return declares(kind)
}

func kindsOf(texts []string) []ruleKind {
	kinds := make([]ruleKind, len(texts))
	for i, text := range texts {
		kinds[i] = kindOfRule(text)
	}

	return kinds
}

// openingOf is how many @layer rules open a sheet.
func openingOf(kinds []ruleKind) int {
	first := slices.IndexFunc(kinds, func(k ruleKind) bool { return k != layerStatement })
	if first < 0 || !declares(kinds[first]) {
		return 0
	}

	return first
}

// onlyDeclares reports whether a sheet holds @import and @namespace rules alone, after what opens it.
func onlyDeclares(kinds []ruleKind) bool {
	rest := kinds[openingOf(kinds):]

	return !slices.ContainsFunc(rest, func(k ruleKind) bool { return !declares(k) })
}

// namespacesOf is the text of the @namespace rules of a sheet, each ended.
func namespacesOf(has *ui.Sheet) string {
	var declared strings.Builder
	for at := 0; ; at++ {
		text := has.Rule(at)
		switch kindOfRule(text) { //nolint:exhaustive // the others declare no prefix
		case namespaceRule:
			declared.WriteString(ended(text))
		case otherRule:
			return declared.String()
		}
	}
}

// namespaceOf is what an @namespace rule declares: a prefix, "" for the default, and an address.
func namespaceOf(text string) (string, string) {
	var said []string
	for _, token := range tokensOf(text) {
		switch token.Kind { //nolint:exhaustive // the others say nothing here
		case css.Ident, css.String, css.URL:
			said = append(said, token.Text)
		}
	}

	switch len(said) {
	case 0:
		return "", ""
	case 1:
		return "", said[0]
	default:
		return said[0], said[1]
	}
}

// namespaceDeclared answers a script what an @namespace rule declares.
func namespaceDeclared(a arguments) (any, error) {
	prefix, address := namespaceOf(a.text(0))

	return []string{prefix, address}, nil
}
