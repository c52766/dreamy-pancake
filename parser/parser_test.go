package parser_test

import (
	"testing"

	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
	v "github.com/c52766/dreamy-pancake/value"
	"github.com/stretchr/testify/assert"
)

var tn = tokenizer.New

func TestInteger(t *testing.T) {
	tokenizer := tn("42")
	result, err := parser.IntegerExpression(tokenizer)
	assert.Equal(t, nil, err)
	assert.True(t, result.Equals(v.NewInteger(42)))
}

func TestSymbol(t *testing.T) {
	tokenizer := tn("foo")
	result, err := parser.SymbolExpression(tokenizer)
	assert.Equal(t, nil, err)
	assert.True(t, result.Equals(v.NewSymbol("foo")))
}

func TestQuote(t *testing.T) {
	tokenizer := tn("'foo")
	result, err := parser.QuoteExpression(tokenizer)
	assert.Equal(t, nil, err)
	assert.True(t, result.Equals(v.NewCons(v.NewSymbol("quote"), v.NewCons(v.NewSymbol("foo"), v.NewNil()))))
}

func TestList(t *testing.T) {
	tokenizer := tn("(1 2 3)")
	result, err := parser.ListExpression(tokenizer)
	assert.Equal(t, nil, err)
	println(result.String())
	assert.True(t, result.Equals(v.NewCons(v.NewInteger(1), v.NewCons(v.NewInteger(2), v.NewCons(v.NewInteger(3), v.NewNil())))))
}

func TestListNil(t *testing.T) {
	tokenizer := tn("()")
	result, err := parser.ListExpression(tokenizer)
	assert.Equal(t, nil, err)
	println(result.String())
	assert.True(t, result.Equals(v.NewNil()))
}

func TestListPair(t *testing.T) {
	tokenizer := tn("(1 . 2)")
	result, err := parser.ListExpression(tokenizer)
	assert.Equal(t, nil, err)
	println(result.String())
	assert.True(t, result.Equals(v.NewCons(v.NewInteger(1), v.NewInteger(2))))
}

func TestString(t *testing.T) {
	tr := tn(`"foo"`)
	result, err := parser.StringExpression(tr)
	assert.Equal(t, err, nil)
	assert.True(t, result.Equals(v.NewString("foo")))
}
