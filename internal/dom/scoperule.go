package dom

import (
	"iter"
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
// end, as CSSOM writes them, nil for one it does not give. A start in a style rule, which the script
// says, is relative to that rule.
func scopeLimits(a arguments) (any, error) {
	text, nested := a.text(0), a.flag(1)

	limits := [2]any{}
	if held, rest, starts := inParentheses(text); starts {
		limits[0] = scopeSelectors(held, nested)
		text = rest
	}
	word, after := beforeParentheses(text)
	if held, _, ends := inParentheses(after); ends && strings.EqualFold(word, "to") {
		limits[1] = scopeSelectors(held, false)
	}

	return limits[:], nil
}

// beforeParentheses is what a text says before its first parenthesis, comments and spaces left out, and
// the text from there on.
func beforeParentheses(text string) (string, string) {
	var said strings.Builder
	for at := range outsideStrings(text) {
		if text[at] == '(' {
			return said.String(), text[at:]
		}
		if !space(text[at]) {
			said.WriteByte(text[at])
		}
	}

	return said.String(), ""
}

// inParentheses is what the parentheses that text begins with hold, and what follows them; false for a
// text that begins otherwise.
func inParentheses(text string) (string, string, bool) {
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "(") {
		return "", text, false
	}

	for at, depth := range outsideStrings(text) {
		if text[at] == ')' && depth == 1 {
			return text[1:at], text[at+1:], true
		}
	}

	return text[1:], "", true
}

// scopeSelectors are the selectors of a list as CSSOM writes them: each is written as one of a nested
// rule, with the & that it was not given where relative says that it has one.
func scopeSelectors(list string, relative bool) string {
	var written []string
	for _, one := range betweenCommas(list) {
		written = append(written, scopeSelector(one, relative))
	}

	return strings.Join(written, ", ")
}

func scopeSelector(text string, relative bool) string {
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
	if !relative && !strings.HasPrefix(text, "&") {
		selector = strings.TrimPrefix(selector, "& ")
	}

	return selector
}

// betweenCommas are the parts of a list, split at its commas outside of any brackets.
func betweenCommas(list string) []string {
	var parts []string
	from := 0
	for at, depth := range outsideStrings(list) {
		if list[at] == ',' && depth == 0 {
			parts = append(parts, list[from:at])
			from = at + 1
		}
	}

	return append(parts, list[from:])
}

// outsideStrings are the places of a CSS text that stand in no string and in no comment and are not
// escaped, each with how many brackets it is in. A closing one is in those it closes.
func outsideStrings(text string) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		depth := 0
		quote := byte(0)
		for at := 0; at < len(text); at++ {
			c := text[at]
			switch {
			case c == '\\':
				at++
				continue
			case quote != 0:
				if c == quote {
					quote = 0
				}
				continue
			case c == '"' || c == '\'':
				quote = c
				continue
			case strings.HasPrefix(text[at:], "/*"):
				ends := strings.Index(text[at+2:], "*/")
				if ends < 0 {
					return
				}
				at += ends + 3
				continue
			}

			if !yield(at, depth) {
				return
			}
			switch c {
			case '(', '[':
				depth++
			case ')', ']':
				depth--
			}
		}
	}
}
