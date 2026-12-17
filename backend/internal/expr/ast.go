package expr

import (
	"fmt"
	"strings"
)

// node is an element of the syntax tree. Every node knows the position, in
// Unicode code points, that errors raised while evaluating it should point at:
// the operator for operations, the name for calls.
type node interface {
	position() int
	// String renders the node as an s-expression, used in tests and logs.
	String() string
}

type (
	// numberNode is a numeric literal.
	numberNode struct {
		pos  int
		text string
	}
	// constNode is pi, e or ans.
	constNode struct {
		pos  int
		name string // canonical: "pi", "e" or "ans"
	}
	// unaryNode is a unary plus or minus.
	unaryNode struct {
		pos int
		op  byte // '+' or '-'
		x   node
	}
	// binaryNode is + - * / or ^. Implicit multiplication is a '*' node.
	binaryNode struct {
		pos      int
		op       byte
		implicit bool
		l, r     node
	}
	// postfixNode is the factorial '!' or percent '%'.
	postfixNode struct {
		pos int
		op  byte
		x   node
	}
	// callNode is a function call.
	callNode struct {
		pos  int
		name string // lower case
		args []node
	}
)

func (n numberNode) position() int  { return n.pos }
func (n constNode) position() int   { return n.pos }
func (n unaryNode) position() int   { return n.pos }
func (n binaryNode) position() int  { return n.pos }
func (n postfixNode) position() int { return n.pos }
func (n callNode) position() int    { return n.pos }

func (n numberNode) String() string { return n.text }
func (n constNode) String() string  { return n.name }
func (n unaryNode) String() string {
	return fmt.Sprintf("(%c %s)", n.op, n.x)
}
func (n binaryNode) String() string {
	op := string(n.op)
	if n.implicit {
		op = "*i"
	}
	return fmt.Sprintf("(%s %s %s)", op, n.l, n.r)
}
func (n postfixNode) String() string {
	return fmt.Sprintf("(%c %s)", n.op, n.x)
}
func (n callNode) String() string {
	parts := make([]string, len(n.args))
	for i, a := range n.args {
		parts[i] = a.String()
	}
	return fmt.Sprintf("(%s %s)", n.name, strings.Join(parts, " "))
}
