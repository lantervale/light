package dom

import (
	"strings"

	"github.com/lantervale/ember/css"
)

// tokensOf are the tokens of a text, but for the one that marks its end.
func tokensOf(text string) []css.Token {
	tokens := css.Tokenize(text)
	if last := len(tokens) - 1; last >= 0 && tokens[last].Kind == css.EOF {
		return tokens[:last]
	}

	return tokens
}

// leavesTheSelector reports whether a text holds what ends a selector, or begins something else,
// outside of any brackets: put before a block, it would be more than one.
func leavesTheSelector(text string) bool {
	depth := 0
	for _, token := range tokensOf(text) {
		switch token.Kind { //nolint:exhaustive // the others may stand in a selector
		case css.Function, css.LParen, css.LBracket:
			depth++
		case css.RParen, css.RBracket:
			depth--
		case css.Semicolon, css.LBrace, css.RBrace, css.AtKeyword:
			if depth <= 0 {
				return true
			}
		}
	}

	return false
}

// scopeLimits answers what an @scope rule says before its block: the selectors of its start and of its
// end, as CSSOM writes them, nil for one it does not give.
func scopeLimits(a arguments) (any, error) {
	limits := [2]any{}
	at := 0
	for _, part := range bracketed(a.text(0)) {
		if part.after == "to" {
			at = 1
		}
		if at < len(limits) {
			limits[at] = scopeSelectors(part.held)
		}
		at++
	}

	return limits[:], nil
}

// bracket is what a pair of parentheses holds, and the word before it.
type bracket struct{ after, held string }

func bracketed(text string) []bracket {
	var all []bracket
	var word, held strings.Builder
	depth := 0
	for _, token := range tokensOf(text) {
		closes := token.Kind == css.RParen
		if closes {
			depth--
		}
		switch {
		case closes && depth == 0:
			all = append(all, bracket{strings.ToLower(strings.TrimSpace(word.String())), held.String()})
			word.Reset()
			held.Reset()
		case depth > 0:
			held.WriteString(token.String())
		case token.Kind != css.LParen:
			word.WriteString(token.String())
		}
		if token.Kind == css.LParen || token.Kind == css.Function {
			depth++
		}
	}

	return all
}

// scopeSelectors are the selectors of a list as CSSOM writes them: each is written as one of a nested
// rule, without the & that it was not given.
func scopeSelectors(list string) string {
	var written []string
	for _, one := range betweenCommas(list) {
		written = append(written, scopeSelector(one))
	}

	return strings.Join(written, ", ")
}

func scopeSelector(text string) string {
	text = strings.TrimSpace(text)
	parts, _ := css.ParseRules("", "a { "+text+" { color: red } }", css.Browser())
	if len(parts) != 1 {
		return text
	}

	_, inner, nested := strings.Cut(css.RuleWritten(parts[0]), "{")
	selector, _, whole := strings.Cut(inner, "{")
	if !nested || !whole {
		return text
	}
	selector = strings.TrimSpace(selector)
	if !strings.HasPrefix(text, "&") {
		selector = strings.TrimPrefix(selector, "& ")
	}

	return selector
}

// betweenCommas are the parts of a list, split at its commas outside of any brackets.
func betweenCommas(list string) []string {
	var parts []string
	var part strings.Builder
	depth := 0
	for _, token := range tokensOf(list) {
		switch token.Kind { //nolint:exhaustive // the others are of a part
		case css.Function, css.LParen, css.LBracket:
			depth++
		case css.RParen, css.RBracket:
			depth--
		case css.Comma:
			if depth == 0 {
				parts = append(parts, part.String())
				part.Reset()
				continue
			}
		}
		part.WriteString(token.String())
	}

	return append(parts, part.String())
}
