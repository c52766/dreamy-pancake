package parser_test

import (
	"testing"

	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/token"
	"github.com/c52766/dreamy-pancake/tokenizer"
	vp "github.com/c52766/dreamy-pancake/value"
	"github.com/stretchr/testify/assert"
)

func ok(
	t *testing.T,
	parser func(*tokenizer.Tokenizer) (*vp.Value, error),
	program string,
	expected *vp.Value,
) {
	t.Helper()

	tokenizer := tokenizer.New(program)
	actual, err := parser(tokenizer)

	assert.Nil(t, err)
	if !assert.True(t, actual.Equals(expected)) {
		println(expected.String())
		println(actual.String())
	}

	actualT, err := tokenizer.Peek()
	assert.Nil(t, err)
	assert.Equal(t, token.EOF, actualT.Kind())
}

func TestS(t *testing.T) {
	var (
		v []*vp.Value
		e error
	)

	v, e = parser.Program(tokenizer.New(`42 foo ("hello") bar`))
	assert.Nil(t, e)
	assert.Equal(t, 4, len(v))
	assert.True(t, v[0].Equals(vp.NewInteger(42)))
	assert.True(t, v[1].Equals(vp.NewSymbol("foo")))
	assert.True(t, v[2].Equals(vp.NewCons(
		vp.NewString("hello"),
		vp.NewNil(),
	)))
	assert.True(t, v[3].Equals(vp.NewSymbol("bar")))
}

func TestLiteral(t *testing.T) {
	// Integer
	ok(t, parser.Literal, `42`, vp.NewInteger(42))

	// Symbol
	ok(t, parser.Literal, `foo`, vp.NewSymbol("foo"))

	// String
	ok(t, parser.Literal, `"hello"`, vp.NewString("hello"))

	// True
	ok(t, parser.Literal, `#t`, vp.NewTrue())
}

func TestQuote(t *testing.T) {
	ok(t, parser.Quote, `'42`, vp.NewCons(
		vp.NewSymbol("quote"),
		vp.NewCons(
			vp.NewInteger(42),
			vp.NewNil(),
		),
	))
}

func TestQuasiquote(t *testing.T) {
	ok(t, parser.Quote, "`42", vp.NewCons(
		vp.NewSymbol("quasiquote"),
		vp.NewCons(
			vp.NewInteger(42),
			vp.NewNil(),
		),
	))
}

func TestUnquote(t *testing.T) {
	ok(t, parser.Quote, ",42", vp.NewCons(
		vp.NewSymbol("unquote"),
		vp.NewCons(
			vp.NewInteger(42),
			vp.NewNil(),
		),
	))
}

func TestList(t *testing.T) {
	ok(t, parser.ListHead, `()`, vp.NewNil())

	ok(t, parser.ListHead, `(1)`, vp.NewCons(
		vp.NewInteger(1),
		vp.NewNil(),
	))

	ok(t, parser.ListHead, `(1 2)`, vp.NewCons(
		vp.NewInteger(1),
		vp.NewCons(
			vp.NewInteger(2),
			vp.NewNil(),
		),
	))

	ok(t, parser.ListHead, `(1 . 2)`, vp.NewCons(
		vp.NewInteger(1),
		vp.NewInteger(2),
	))
}
