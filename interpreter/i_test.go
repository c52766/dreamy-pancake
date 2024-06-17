package interpreter_test

import (
	"errors"
	"testing"

	"github.com/c52766/dreamy-pancake/interpreter"
	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
	vp "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
	"github.com/stretchr/testify/assert"
)

func run(t *testing.T, program string) (*vp.Value, error) {
	return runWithResolver(t, program, "", "")
}

func runWithResolver(t *testing.T, program string, libraryName string, library string) (*vp.Value, error) {
	t.Helper()
	prog, err := parser.Program(tokenizer.New(program))
	if err != nil {
		return nil, err
	}
	i := interpreter.New()
	i.SetResolver(func(s string) ([]*vp.Value, error) {
		if s == libraryName {
			return parser.Program(tokenizer.New(library))
		}
		return nil, errors.New("missing module")
	})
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

	_, e = run(t, "(define 1 1)")
	assert.Nil(t, e)

	_, e = run(t, "(define (a) '(1 2 3))")
	assert.NotNil(t, e)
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

	// cons in cons
	v, e = run(t, "(define fn (lambda ((a . b) c) (+ a b c))) (fn '(1 . 2) 4)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(7)))
}

func TestSpecialFormSetL(t *testing.T) {
	// capture arguments
	v, e := run(t, `
		(setq cnt (lambda (c)
			(lambda ()
				(setl c (+ c 1)))))
		(setq counter (cnt 0))
		(counter)
		(counter)
	`)
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(2)))

	// capture local variables
	v, e = run(t, `
		(setq cnt (lambda ()
			(setq c 0)
			(lambda ()
				(setl c (+ c 1)))))
		(setq counter (cnt))
		(counter)
		(counter)
	`)
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(2)))

	// faraway variables
	v, e = run(t, `
		(setq foo (lambda (x) (lambda () (lambda () x))))
		(((foo 42)))
	`)
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(42)))
}

func TestSpecialFormRequire(t *testing.T) {
	var (
		v *vp.Value
		e error
	)

	v, e = runWithResolver(
		t,
		`
			(require "library")
			(bar)
			(bar)
		`,
		"library",
		`
			(setq foo 0)
			(setq bar (lambda ()
				(setl foo (+ foo 1))))
		`,
	)
	assert.Equal(t, nil, e)
	assert.True(t, v.Equals(vp.NewInteger(2)))
}

func TestSpecialFormEval(t *testing.T) {
	v, e := run(t, "(eval 1)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(1)))

	_, e = run(t, "(eval 'foo)")
	assert.NotNil(t, e)

	v, e = run(t, "(setq foo 'bar) (eval 'foo)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewSymbol("bar")))
}

func TestSpecialFormMatch(t *testing.T) {
	v, e := run(t, "(match a 1)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewTrue()))

	v, e = run(t, "(match 1 1)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewTrue()))

	v, e = run(t, "(match 1 2)")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewNil()))

	v, e = run(t, "(match (a . b) '(1 2 3)) b")
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewCons(
		vp.NewInteger(2),
		vp.NewCons(
			vp.NewInteger(3),
			vp.NewNil(),
		),
	)))
}

func TestEvaluateCons(t *testing.T) {
	v, e := run(t, `(- 2 1)`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(1)))

	// spread
	v, e = run(t, `(define list '(2 1)) (- . list)`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(1)))
}

func TestQuasiquote(t *testing.T) {
	v, e := run(t, `(quasiquote 1)`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(1)))

	v, e = run(t, `(quasiquote (+ 1 2))`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewCons(
		vp.NewSymbol("+"),
		vp.NewCons(
			vp.NewInteger(1),
			vp.NewCons(
				vp.NewInteger(2),
				vp.NewNil(),
			),
		),
	)))

	v, e = run(t, `(quasiquote (unquote (+ 1 2)))`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewInteger(3)))

	v, e = run(t, `(quasiquote (+ 1 (unquote (+ 1 1))))`)
	assert.Nil(t, e)
	assert.True(t, v.Equals(vp.NewCons(
		vp.NewSymbol("+"),
		vp.NewCons(
			vp.NewInteger(1),
			vp.NewCons(
				vp.NewInteger(2),
				vp.NewNil(),
			),
		),
	)))
}
