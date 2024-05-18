package interpreter_test

import (
	"testing"

	"github.com/c52766/dreamy-pancake/interpreter"
	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
	vp "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
	"github.com/stretchr/testify/assert"
)

func run(t *testing.T, program string) (*vp.Value, error) {
	t.Helper()
	prog, err := parser.Program(tokenizer.New(program))
	if err != nil {
		return nil, err
	}
	i := interpreter.New()
	var result *vp.Value
	for _, e := range prog {
		result, err = i.Eval(e)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func TestSpecialFormIf(t *testing.T) {
	v, e := run(t, "(if 1 2 3)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(2)))

	v, e = run(t, "(if () 2 3)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(3)))
}

func TestSpecialFormSetq(t *testing.T) {
	v, e := run(t, "(setq foo 42) foo")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(42)))

	_, e = run(t, "(setq 42 foo)")
	assert.NotEqual(t, nil, e)
}

func TestSpecialFormLambda(t *testing.T) {
	v, e := run(t, "((lambda () 42))")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(42)))

	// with arguments
	v, e = run(t, "((lambda (a) a) 'foo)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewSymbol("foo")))

	// named
	v, e = run(t, "(setq fn (lambda () 1)) (fn)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(1)))

	// too few
	_, e = run(t, "(setq fn (lambda (a b) ())) (fn 1)")
	assert.NotEqual(t, nil, e)

	// vla 1
	v, e = run(t, "(setq fn (lambda (a . b) b)) (fn 1 2 3)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(valueutil.FromSlice([]*vp.Value{vp.NewInteger(2), vp.NewInteger(3)})))

	// vla 2
	v, e = run(t, "(setq fn (lambda a a)) (fn 2 3)")
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(valueutil.FromSlice([]*vp.Value{vp.NewInteger(2), vp.NewInteger(3)})))
}
