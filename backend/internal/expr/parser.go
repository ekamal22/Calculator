package expr

import (
	"strings"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

// Limits (PRD section 8.1).
const (
	// MaxLength is the longest expression accepted, in characters.
	MaxLength = 512
	// MaxDepth is the deepest nesting of parentheses and calls accepted.
	MaxDepth = 64
)

// The grammar, lowest precedence first. Binary + and - are told apart from
// unary signs by position alone: a sign is unary exactly where an operand is
// expected (at the start, after an operator, after "(" or ","), and binary
// exactly after a complete operand. Implicit multiplication never starts at a
// sign, so "2 -3" is a subtraction while "2(-3)" is a product.
//
//	expression     = additive ;
//	additive       = multiplicative { ("+" | "-") multiplicative } ;
//	multiplicative = unary { ("*" | "/") unary | implicit } ;
//	implicit       = power ;       (* only where a number, name or "(" follows *)
//	unary          = ("+" | "-") unary | power ;
//	power          = postfix [ "^" unary ] ;
//	postfix        = primary { "!" | "%" } ;
//	primary        = number | constant | call | "(" expression ")" ;
//	call           = name "(" [ expression { "," expression } ] ")" ;
type parser struct {
	toks  []token
	i     int
	depth int
	end   int // offset just past the last character, for end-of-input errors
}

// parse turns an expression into a syntax tree.
func parse(expression string) (node, error) {
	src := []rune(expression)
	if len(src) > MaxLength {
		return nil, apperr.Newf(apperr.KindUnprocessable, apperr.CodeExpressionTooComplex,
			"Expression is too long (limit %d characters)", MaxLength)
	}
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	if len(toks) == 0 {
		return nil, syntaxError(0, "Enter an expression")
	}
	p := &parser{toks: toks, end: len(src)}
	n, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind != tokEOF {
		return nil, p.unexpected(t)
	}
	return n, nil
}

func (p *parser) peek() token {
	if p.i >= len(p.toks) {
		return token{kind: tokEOF, pos: p.end}
	}
	return p.toks[p.i]
}

func (p *parser) next() token {
	t := p.peek()
	if t.kind != tokEOF {
		p.i++
	}
	return t
}

func (p *parser) unexpected(t token) error {
	if t.kind == tokEOF {
		return syntaxError(t.pos, "Unexpected end of expression at position %d", t.pos)
	}
	return syntaxError(t.pos, "Unexpected '%s' at position %d", t.text, t.pos)
}

func (p *parser) parseAdditive() (node, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind != tokPlus && t.kind != tokMinus {
			return left, nil
		}
		p.next()
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		op := byte('+')
		if t.kind == tokMinus {
			op = '-'
		}
		left = binaryNode{pos: t.pos, op: op, l: left, r: right}
	}
}

func (p *parser) parseMultiplicative() (node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		switch {
		case t.kind == tokStar || t.kind == tokSlash:
			p.next()
			right, err := p.parseUnary()
			if err != nil {
				return nil, err
			}
			op := byte('*')
			if t.kind == tokSlash {
				op = '/'
			}
			left = binaryNode{pos: t.pos, op: op, l: left, r: right}
		case startsPrimary(t):
			// Two adjacent number literals ("2 3", "1.2.3") are ambiguous and
			// rejected; every other juxtaposition is a product.
			if t.kind == tokNumber && p.i > 0 && p.toks[p.i-1].kind == tokNumber {
				return nil, p.unexpected(t)
			}
			right, err := p.parsePower()
			if err != nil {
				return nil, err
			}
			left = binaryNode{pos: t.pos, op: '*', implicit: true, l: left, r: right}
		default:
			return left, nil
		}
	}
}

func startsPrimary(t token) bool {
	return t.kind == tokNumber || t.kind == tokIdent || t.kind == tokLParen
}

func (p *parser) parseUnary() (node, error) {
	t := p.peek()
	if t.kind == tokPlus || t.kind == tokMinus {
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		op := byte('+')
		if t.kind == tokMinus {
			op = '-'
		}
		return unaryNode{pos: t.pos, op: op, x: x}, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (node, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tokCaret {
		p.next()
		exp, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return binaryNode{pos: t.pos, op: '^', l: base, r: exp}, nil
	}
	return base, nil
}

func (p *parser) parsePostfix() (node, error) {
	x, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind != tokBang && t.kind != tokPercent {
			return x, nil
		}
		p.next()
		x = postfixNode{pos: t.pos, op: t.text[0], x: x}
	}
}

func (p *parser) enter(pos int) error {
	p.depth++
	if p.depth > MaxDepth {
		return apperr.Newf(apperr.KindUnprocessable, apperr.CodeExpressionTooComplex,
			"Expression is nested too deeply (limit %d levels)", MaxDepth).WithPosition(pos)
	}
	return nil
}

func (p *parser) parsePrimary() (node, error) {
	t := p.next()
	switch t.kind {
	case tokNumber:
		return numberNode{pos: t.pos, text: t.text}, nil
	case tokIdent:
		return p.parseName(t)
	case tokLParen:
		if err := p.enter(t.pos); err != nil {
			return nil, err
		}
		x, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		if err := p.expectClose(t); err != nil {
			return nil, err
		}
		p.depth--
		return x, nil
	default:
		return nil, p.unexpected(t)
	}
}

// expectClose consumes the ")" that matches open.
func (p *parser) expectClose(open token) error {
	t := p.peek()
	switch t.kind {
	case tokRParen:
		p.next()
		return nil
	case tokEOF:
		return syntaxError(open.pos, "Unmatched '(' at position %d", open.pos)
	default:
		return p.unexpected(t)
	}
}

// symbolNames maps the notation the keypad shows to the canonical ASCII names.
var symbolNames = map[string]string{
	"π":     "pi",
	"√":     "sqrt",
	"∛":     "cbrt",
	"sin⁻¹": "asin",
	"cos⁻¹": "acos",
	"tan⁻¹": "atan",
}

// parseName handles constants and function calls.
func (p *parser) parseName(t token) (node, error) {
	name := strings.ToLower(t.text)
	if canonical, ok := symbolNames[name]; ok {
		name = canonical
	}
	if isConstant(name) {
		return constNode{pos: t.pos, name: name}, nil
	}
	fn, ok := functions[name]
	if !ok {
		return nil, apperr.Newf(apperr.KindUnprocessable, apperr.CodeUnknownIdentifier,
			"Unknown function or constant '%s' at position %d", t.text, t.pos).WithPosition(t.pos)
	}
	open := p.peek()
	if open.kind != tokLParen {
		return nil, syntaxError(t.pos, "Expected '(' after '%s' at position %d", t.text, t.pos)
	}
	p.next()
	if err := p.enter(open.pos); err != nil {
		return nil, err
	}
	var args []node
	if p.peek().kind != tokRParen {
		for {
			a, err := p.parseAdditive()
			if err != nil {
				return nil, err
			}
			args = append(args, a)
			if p.peek().kind != tokComma {
				break
			}
			p.next()
		}
	}
	if err := p.expectClose(open); err != nil {
		return nil, err
	}
	p.depth--
	if len(args) < fn.minArgs || len(args) > fn.maxArgs {
		return nil, syntaxError(t.pos, "%s needs %s at position %d", t.text, fn.arity(), t.pos)
	}
	return callNode{pos: t.pos, name: name, args: args}, nil
}
