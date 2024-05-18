// Program = Expression*
//
// Expression = QuoteExpression
//            | IntegerExpression
//            | SymbolExpression
//            | StringExpression
//            | ListExpression
//
// QuoteExpression = QUOTE Expression
//
// IntegerExpression = INTEGER
//
// SymbolExpression = SYMBOL
//
// StringExpression = STRING
//
// ListExpression = LEFTPAREN Expression* (DOT Expression)? RIGHTPAREN

package parser

import (
	"github.com/c52766/dreamy-pancake/token"
	"github.com/c52766/dreamy-pancake/tokenizer"
	vp "github.com/c52766/dreamy-pancake/value"
)

var _ error = (*ParseError)(nil)

type tr = tokenizer.Tokenizer
type v = vp.Value
type parser = func(*tr) (*v, error)

func Program(tr *tr) ([]*v, error) {
	prog := []*v{}

	for {
		if err := isSign(tr, token.EOF); err == nil {
			break
		}

		expr, err := Expression(tr)
		if err != nil {
			return nil, err
		}

		prog = append(prog, expr)
	}

	return prog, nil
}

var memoExpression parser

func Expression(tr *tr) (*v, error) {
	if memoExpression == nil {
		memoExpression = anyOf(QuoteExpression, IntegerExpression, SymbolExpression, StringExpression, ListExpression)
	}
	return memoExpression(tr)
}

func QuoteExpression(tr *tr) (*v, error) {
	err := isSign(tr, token.Quote)
	if err != nil {
		return nil, err
	}

	expr, err := Expression(tr)
	if err != nil {
		return nil, err
	}

	return vp.NewCons(
		vp.NewSymbol("quote"),
		vp.NewCons(
			expr,
			vp.NewNil(),
		),
	), nil
}

func IntegerExpression(tr *tr) (*v, error) {
	t, err := is(tr, token.Integer)
	if err != nil {
		return nil, err
	}

	value, _ := t.ExpectInteger()
	return vp.NewInteger(value), nil
}

func SymbolExpression(tr *tr) (*v, error) {
	t, err := is(tr, token.Symbol)
	if err != nil {
		return nil, err
	}

	value, _ := t.ExpectSymbol()
	return vp.NewSymbol(value), nil
}

func StringExpression(tr *tr) (*v, error) {
	t, err := is(tr, token.String)
	if err != nil {
		return nil, err
	}

	value, _ := t.ExpectString()
	return vp.NewString(value), nil
}

func ListExpression(tr *tr) (*v, error) {
	if err := isSign(tr, token.LeftParen); err != nil {
		return nil, err
	}

	// 要素数が0
	if isSign(tr, token.RightParen) == nil {
		return vp.NewNil(), nil
	}

	values := []*vp.Value{}

	for {
		expr, err := Expression(tr)
		if err != nil {
			break
		}

		values = append(values, expr)
	}

	var lastCdr *vp.Value
	if isSign(tr, token.Dot) == nil {
		var err error
		lastCdr, err = Expression(tr)
		if err != nil {
			return nil, err
		}
	}

	// 閉じ括弧がない
	if err := isSign(tr, token.RightParen); err != nil {
		return nil, err
	}

	last := vp.NewNil()
	if lastCdr != nil {
		last = lastCdr
	}

	for i := len(values) - 1; 0 <= i; i-- {
		last = vp.NewCons(values[i], last)
	}

	return last, nil
}

// tr.Peekを呼び、エラーはそのまま返し、TokenKindが一致しない場合はParseErrorを返し、
// 合致したらtr.Consumeを呼んでからそのトークンを返す。
func is(tr *tr, kind token.TokenKind) (token.Token, error) {
	t, err := tr.Peek()
	if err != nil {
		return token.Zero, err
	}
	if t.Is(kind) {
		return tr.Consume()
	}
	return token.Zero, newError(t, kind)
}

// isの結果から第1戻り値を捨てる。
func isSign(tr *tr, kind token.TokenKind) error {
	_, err := is(tr, kind)
	return err
}

func anyOf(parsers ...parser) parser {
	if len(parsers) == 0 {
		panic("len(parsers) == 0")
	}

	return func(t *tr) (*v, error) {
		errors := []*ParseError{}

		for _, p := range parsers {
			v, err := p(t)

			if err == nil {
				return v, nil
			}

			cast, isParseError := err.(*ParseError)
			if !isParseError {
				return nil, err
			}

			errors = append(errors, cast)
		}

		return nil, errors[len(errors)-1]
	}
}
