package expr

import (
	"strings"
	"unicode"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNumber
	tokIdent
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokCaret
	tokBang
	tokPercent
	tokLParen
	tokRParen
	tokComma
)

// token is a lexical element. pos is the offset of its first character in
// Unicode code points; text is the source text of the token.
type token struct {
	kind tokenKind
	text string
	pos  int
}

func syntaxError(pos int, format string, args ...any) *apperr.Error {
	return apperr.Newf(apperr.KindUnprocessable, apperr.CodeSyntaxError, format, args...).WithPosition(pos)
}

// lex splits the expression into tokens. Operators accept the aliases the
// keypad produces: × for *, ÷ for / and the minus sign U+2212 for -. The
// character π is the constant pi, √ and ∛ are the functions sqrt and cbrt, and
// sin⁻¹, cos⁻¹ and tan⁻¹ are asin, acos and atan. Each is an alias: the ASCII
// names are always accepted too, and positions count code points either way.
//
// A number is digits with an optional fraction and an optional exponent. The
// exponent letter must be written directly after the digits and be followed by
// at least one digit, with an optional sign in between: "2e3" and "2e-3" are
// numbers, while "2e", "2 e3" and "2e+x" are the number 2 followed by the
// constant e. Spaces therefore always make the constant reading explicit.
func lex(src []rune) ([]token, error) {
	var toks []token
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case isDigit(c) || (c == '.' && i+1 < len(src) && isDigit(src[i+1])):
			end := scanNumber(src, i)
			toks = append(toks, token{tokNumber, string(src[i:end]), i})
			i = end
		case c == 'π' || c == '√' || c == '∛':
			toks = append(toks, token{tokIdent, string(c), i})
			i++
		case unicode.IsLetter(c):
			end := i + 1
			for end < len(src) && src[end] != 'π' && (unicode.IsLetter(src[end]) || isDigit(src[end]) || src[end] == '_') {
				end++
			}
			end += inverseSuffix(src, i, end)
			toks = append(toks, token{tokIdent, string(src[i:end]), i})
			i = end
		case c == '*' && i+1 < len(src) && src[i+1] == '*':
			return nil, syntaxError(i, "Use ^ for powers, not ** (position %d)", i)
		default:
			kind, ok := operatorKind(c)
			if !ok {
				return nil, syntaxError(i, "Unexpected character '%c' at position %d", c, i)
			}
			toks = append(toks, token{kind, string(c), i})
			i++
		}
	}
	return toks, nil
}

// inverseSuffix returns 2 when the identifier src[start:end] is sin, cos or tan
// (in any case) and is followed by the superscript "-1" (U+207B U+00B9), else 0.
func inverseSuffix(src []rune, start, end int) int {
	if end+1 >= len(src) || src[end] != '⁻' || src[end+1] != '¹' {
		return 0
	}
	switch strings.ToLower(string(src[start:end])) {
	case "sin", "cos", "tan":
		return 2
	}
	return 0
}

func operatorKind(c rune) (tokenKind, bool) {
	switch c {
	case '+':
		return tokPlus, true
	case '-', '−':
		return tokMinus, true
	case '*', '×':
		return tokStar, true
	case '/', '÷':
		return tokSlash, true
	case '^':
		return tokCaret, true
	case '!':
		return tokBang, true
	case '%':
		return tokPercent, true
	case '(':
		return tokLParen, true
	case ')':
		return tokRParen, true
	case ',':
		return tokComma, true
	}
	return 0, false
}

func isDigit(c rune) bool { return c >= '0' && c <= '9' }

// scanNumber returns the end offset of the number starting at i.
func scanNumber(src []rune, i int) int {
	j := i
	for j < len(src) && isDigit(src[j]) {
		j++
	}
	if j < len(src) && src[j] == '.' {
		j++
		for j < len(src) && isDigit(src[j]) {
			j++
		}
	}
	if j < len(src) && (src[j] == 'e' || src[j] == 'E') {
		k := j + 1
		if k < len(src) && (src[k] == '+' || src[k] == '-') {
			k++
		}
		if k < len(src) && isDigit(src[k]) {
			for k < len(src) && isDigit(src[k]) {
				k++
			}
			return k
		}
	}
	return j
}

// literalText normalises number text for calc.ParseLiteral: a trailing dot
// ("5.") and a leading dot (".5") are completed.
func literalText(s string) string {
	s = strings.ToLower(s)
	if strings.HasPrefix(s, ".") {
		s = "0" + s
	}
	s = strings.Replace(s, ".e", ".0e", 1)
	s = strings.TrimSuffix(s, ".")
	return s
}
