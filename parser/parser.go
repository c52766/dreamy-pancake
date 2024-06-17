// Program = EOF
//         | Expression Program
//
// Expression = Literal
//            | Quote
//            | ListHead
//
// Literal = INTEGER
//         | SYMBOL
//         | STRING
//         | KEYWORD.True
//
// Quote = QUOTE Expression
//       | QUASIQUOTE Expression
//       | UNQUOTE Expression
//
// ListHead = LEFTPAREN ListBody
//
// ListBody = RIGHTPAREN
//          | Expression ListTail
//
// ListTail = RIGHTPAREN
//          | DOT Expression RIGHTPAREN
//          | Expression ListTail

package parser

import (
	"slices"

	"github.com/c52766/dreamy-pancake/token"
	"github.com/c52766/dreamy-pancake/tokenizer"
	vp "github.com/c52766/dreamy-pancake/value"
)

type tr = *tokenizer.Tokenizer
type v = *vp.Value

// = EOF
// | Expression Program
func Program(tr tr) ([]v, error) {
	result := []v{}

	for {
		t, err := tr.Peek()
		if err != nil {
			return nil, err
		}

		// Program = EOF
		if t.Kind() == token.EOF {
			return result, nil
		}

		// Program = Expression Program
		v, err := Expression(tr)
		if err != nil {
			return nil, err
		}

		result = append(result, v)
	}
}

// = Quote
// | Literal
// | ListHead
func Expression(tr tr) (v, error) {
	var errQuote, errLiteral, errListHead *lookaheadError

	// Expression = Quote
	q, err := Quote(tr)
	if l, ok := err.(*lookaheadError); ok {
		errQuote = l
	} else {
		return q, err
	}

	// Expression = Literal
	lt, err := Literal(tr)
	if l, ok := err.(*lookaheadError); ok {
		errLiteral = l
	} else {
		return lt, err
	}

	// Expression = ListHead
	ls, err := ListHead(tr)
	if l, ok := err.(*lookaheadError); ok {
		errListHead = l
	} else {
		return ls, err
	}

	// create error
	actual, err := tr.Peek()
	if err != nil {
		return nil, err
	}
	return nil, newLookaheadError(
		actual,
		slices.Concat(errQuote.expected, errLiteral.expected, errListHead.expected)...,
	)
}

// = QUOTE Expression
// | QUASIQUOTE Expression
// | UNQUOTE Expression
func Quote(tr tr) (v, error) {
	initial, err := tr.Peek()
	if err != nil {
		return nil, err
	}

	var symbol string
	switch initial.Kind() {
	// Quote = QUOTE Expression
	case token.Quote:
		tr.Consume()
		symbol = "quote"

	// Quote = QUASIQUOTE Expression
	case token.Quasiquote:
		tr.Consume()
		symbol = "quasiquote"

	// Quote = UNQUOTE Expression
	case token.Unquote:
		tr.Consume()
		symbol = "unquote"

	default:
		return nil, newLookaheadError(initial, token.Quote, token.Quasiquote, token.Unquote)
	}

	// Expression
	expr, err := Expression(tr)
	if err != nil {
		return nil, newSyntaxError(err)
	}

	return vp.NewCons(
		vp.NewSymbol(symbol),
		vp.NewCons(
			expr,
			vp.NewNil(),
		),
	), nil
}

// = INTEGER
// | SYMBOL
// | STRING
// | KEYWORD.True
func Literal(tr tr) (v, error) {
	initial, err := tr.Peek()
	if err != nil {
		return nil, err
	}

	switch initial.Kind() {
	// Literal = INTEGER
	case token.Integer:
		tr.Consume()
		value, _ := initial.ExpectInteger()
		return vp.NewInteger(value), nil

	// Literal = SYMBOL
	case token.Symbol:
		tr.Consume()
		value, _ := initial.ExpectSymbol()
		return vp.NewSymbol(value), nil

	// Literal = STRING
	case token.String:
		tr.Consume()
		value, _ := initial.ExpectString()
		return vp.NewString(value), nil

	// Literal = KEYWORD.True
	case token.Keyword:
		switch s, _ := initial.ExpectKeyword(); s {
		case token.True:
			tr.Consume()
			return vp.NewTrue(), nil
		}

		fallthrough

	default:
		return nil, newLookaheadError(initial, token.Integer, token.Symbol, token.String, token.Keyword)
	}
}

// = LEFTPAREN ListBody
func ListHead(tr tr) (v, error) {
	initial, err := tr.Peek()
	if err != nil {
		return nil, err
	}

	// LEFTPAREN
	if initial.Kind() != token.LeftParen {
		return nil, newLookaheadError(initial, token.LeftParen)
	}
	tr.Consume()

	// ListBody
	body, err := ListBody(tr)
	if err != nil {
		return nil, newSyntaxError(err)
	}

	return body, err
}

// = RIGHTPAREN
// | Expression ListTail
func ListBody(tr tr) (v, error) {
	initial, err := tr.Peek()
	if err != nil {
		return nil, err
	}

	switch initial.Kind() {
	// ListBody = RIGHTPAREN
	case token.RightParen:
		tr.Consume()
		return vp.NewNil(), nil

	// ListBody = Expression ListTail
	default:
		// Expression
		car, err := Expression(tr)
		if err != nil {
			if e, ok := err.(*lookaheadError); ok {
				return nil, newLookaheadError(e.actual, append(e.expected, token.RightParen)...)
			}
			return nil, err
		}

		// ListTail
		cdr, err := ListTail(tr)
		if err != nil {
			return nil, newSyntaxError(err)
		}

		return vp.NewCons(car, cdr), nil
	}
}

// = RIGHTPAREN
// | DOT Expression RIGHTPAREN
// | Expression ListTail
func ListTail(tr tr) (v, error) {
	initial, err := tr.Peek()
	if err != nil {
		return nil, err
	}

	switch initial.Kind() {
	// ListTail = RIGHTPAREN
	case token.RightParen:
		tr.Consume()
		return vp.NewNil(), nil

	// ListTail = DOT Expression RIGHTPAREN
	case token.Dot:
		tr.Consume()

		// Expression
		terminal, err := Expression(tr)
		if err != nil {
			return nil, newSyntaxError(err)
		}

		// RIGHTPAREN
		t, err := tr.Peek()
		if err != nil {
			return nil, err
		}
		if t.Kind() != token.RightParen {
			return nil, newSyntaxError(newLookaheadError(t, token.RightParen))
		}
		tr.Consume()

		return terminal, nil

	// ListTail = Expression ListTail
	default:
		// Expression
		car, err := Expression(tr)
		if err != nil {
			if e, ok := err.(*lookaheadError); ok {
				return nil, newLookaheadError(e.actual, append(e.expected, token.RightParen, token.Dot)...)
			}
			return nil, err
		}

		// ListTail
		cdr, err := ListTail(tr)
		if err != nil {
			return nil, newSyntaxError(err)
		}

		return vp.NewCons(car, cdr), nil
	}
}
