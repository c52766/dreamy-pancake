package builtin_test

import (
	"testing"

	"github.com/c52766/dreamy-pancake/interpreter"
	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
	v "github.com/c52766/dreamy-pancake/value"
	"github.com/stretchr/testify/assert"
)

func run(t *testing.T, code string) (*v.Value, error) {
	t.Helper()

	c := interpreter.New()
	prog, err := parser.Program(tokenizer.New(code))
	assert.Nil(t, err)
	var result *v.Value
	for _, p := range prog {
		result, err = c.Eval(p)
		if err != nil {
			return nil, err
		}
	}
	println(code, result.String())
	return result, nil
}

func success(t *testing.T, code string) *v.Value {
	t.Helper()
	result, err := run(t, code)
	assert.Nil(t, err)
	return result
}

func fail(t *testing.T, code string) error {
	t.Helper()
	_, err := run(t, code)
	return err
}

func TestPrint(t *testing.T) {
	assert.True(t, success(t, `(print "foo")`).Equals(v.NewInteger(4)))
	assert.True(t, success(t, `(print "foo" "bar")`).Equals(v.NewInteger(8)))
}

func TestEquals(t *testing.T) {
	assert.True(t, success(t, `(=)`).IsTrue())
	assert.True(t, success(t, `(= ())`).IsTrue())

	assert.True(t, success(t, `(= 1 1)`).IsTrue())
	assert.True(t, success(t, `(= 1 2)`).IsNil())
	assert.True(t, success(t, `(= 'foo 'foo)`).IsTrue())
	assert.True(t, success(t, `(= 'foo 'bar)`).IsNil())
	assert.True(t, success(t, `(= (cons 1 1) (cons 1 1))`).IsTrue())
	assert.True(t, success(t, `(= (cons 1 1) (cons 1 2))`).IsNil())
	assert.True(t, success(t, `(= (cons 1 1) (cons 2 1))`).IsNil())
	assert.True(t, success(t, `(= (cons 1 1) (cons 2 2))`).IsNil())
	assert.True(t, success(t, `(= + +)`).IsNil())
	assert.True(t, success(t, `(= () ())`).IsTrue())
	assert.True(t, success(t, `(= #t #t)`).IsTrue())
	assert.True(t, success(t, `(= "foo" "foo")`).IsTrue())
	assert.True(t, success(t, `(= "foo" "bar")`).IsNil())
	assert.True(t, success(t, `(define l (lambda _ 1)) (= l l)`).IsNil())

	assert.True(t, success(t, `(= 42 "foo")`).IsNil())
}
func TestAdd(t *testing.T) {
	assert.True(t, success(t, `(+)`).Equals(v.NewInteger(0)))
	assert.True(t, success(t, `(+ 1)`).Equals(v.NewInteger(1)))
	assert.True(t, success(t, `(+ 1 1)`).Equals(v.NewInteger(2)))
}

func TestSub(t *testing.T) {
	assert.NotNil(t, fail(t, `(-)`))
	assert.True(t, success(t, `(- 1)`).Equals(v.NewInteger(-1)))
	assert.True(t, success(t, `(- 1 1)`).Equals(v.NewInteger(0)))
	assert.True(t, success(t, `(- 1 1 1)`).Equals(v.NewInteger(-1)))
}

func TestMul(t *testing.T) {
	assert.True(t, success(t, `(*)`).Equals(v.NewInteger(1)))
	assert.True(t, success(t, `(* 2)`).Equals(v.NewInteger(2)))
	assert.True(t, success(t, `(* 2 2)`).Equals(v.NewInteger(4)))
}

func TestInput(t *testing.T) {
	// cannot test
}

func TestToInteger(t *testing.T) {
	assert.True(t, success(t, `(to-integer "1")`).Equals(v.NewInteger(1)))
	assert.True(t, success(t, `(to-integer "42")`).Equals(v.NewInteger(42)))
	assert.NotNil(t, fail(t, `(to-integer "foo")`))
}

func TestToString(t *testing.T) {
	assert.True(t, success(t, `(to-string 42)`).Equals(v.NewString("42")))
	assert.True(t, success(t, `(to-string 42 84)`).Equals(v.NewString("42 84")))
}

func TestCons(t *testing.T) {
	assert.True(t, success(t, `(cons 1 2)`).Equals(v.NewCons(v.NewInteger(1), v.NewInteger(2))))
}

func TestCar(t *testing.T) {
	assert.NotNil(t, fail(t, `(car "foo")`))
	assert.True(t, success(t, `(car (cons 1 2))`).Equals(v.NewInteger(1)))
}
func TestCdr(t *testing.T) {
	assert.NotNil(t, fail(t, `(cdr "foo")`))
	assert.True(t, success(t, `(cdr (cons 1 2))`).Equals(v.NewInteger(2)))
}

func TestLessThan(t *testing.T) {
	assert.True(t, success(t, `(< 1 2)`).IsTrue())
	assert.True(t, success(t, `(< 1 2 3)`).IsTrue())
	assert.True(t, success(t, `(< 1 1)`).IsNil())
	assert.True(t, success(t, `(< 1 1 2)`).IsNil())
	assert.True(t, success(t, `(< 2 1 3)`).IsNil())
}

func TestLessThanOrEqualTo(t *testing.T) {
	assert.True(t, success(t, `(<= 1 2)`).IsTrue())
	assert.True(t, success(t, `(<= 1 2 3)`).IsTrue())
	assert.True(t, success(t, `(<= 1 1)`).IsTrue())
	assert.True(t, success(t, `(<= 1 1 2)`).IsTrue())
	assert.True(t, success(t, `(<= 2 1 3)`).IsNil())
}

func TestTypeOf(t *testing.T) {
	assert.True(t, success(t, `(typeof 42)`).Equals(v.NewSymbol("Integer")))
}

func TestSplit(t *testing.T) {
	assert.True(t, success(t, `(split "," "11,22,33")`).Equals(
		v.NewCons(
			v.NewString("11"),
			v.NewCons(
				v.NewString("22"),
				v.NewCons(
					v.NewString("33"),
					v.NewNil(),
				),
			),
		),
	))
	assert.True(t, success(t, `(split "" "123")`).Equals(
		v.NewCons(
			v.NewString("1"),
			v.NewCons(
				v.NewString("2"),
				v.NewCons(
					v.NewString("3"),
					v.NewNil(),
				),
			),
		),
	))
	assert.True(t, success(t, `(split "" "")`).Equals(
		v.NewNil(),
	))
}

func TestJoin(t *testing.T) {
	assert.True(t, success(t, `(join "," '("1" "2" "3"))`).Equals(v.NewString("1,2,3")))
	assert.True(t, success(t, `(join "" '("1" "2" "3"))`).Equals(v.NewString("123")))
	assert.True(t, success(t, `(join "" ())`).Equals(v.NewString("")))
}

func TestFind(t *testing.T) {
	assert.True(t, success(t, `(find "foo" "foobar")`).Equals(v.NewInteger(0)))
	assert.True(t, success(t, `(find "bar" "foobar")`).Equals(v.NewInteger(3)))
	assert.True(t, success(t, `(find "baz" "foobar")`).Equals(v.NewInteger(-1)))
}
func TestStarts(t *testing.T) {
	assert.True(t, success(t, `(starts "foo" "foobar")`).IsTrue())
	assert.True(t, success(t, `(starts "bar" "foobar")`).IsNil())
	assert.True(t, success(t, `(starts "baz" "foobar")`).IsNil())
}

func TestEnds(t *testing.T) {
	assert.True(t, success(t, `(ends "foo" "foobar")`).IsNil())
	assert.True(t, success(t, `(ends "bar" "foobar")`).IsTrue())
	assert.True(t, success(t, `(ends "baz" "foobar")`).IsNil())
}

func TestRand(t *testing.T) {
	assert.True(t, success(t, `(rand 2)`).Type() == v.Integer)
}

func TestPretty(t *testing.T) {
	assert.True(t, success(t, `(pretty 100)`).Equals(v.NewString("100")))
}

func TestPP(t *testing.T) {
	assert.True(t, success(t, `(pp "foo")`).Equals(v.NewInteger(6)))
}

func TestList(t *testing.T) {
	assert.True(t, success(t, `(list)`).Equals(v.NewNil()))
	assert.True(t, success(t, `(list 1 2)`).Equals(v.NewCons(
		v.NewInteger(1),
		v.NewCons(
			v.NewInteger(2),
			v.NewNil(),
		),
	)))
}

func TestBegin(t *testing.T) {
	assert.True(t, success(t, `(begin)`).Equals(v.NewNil()))
	assert.True(t, success(t, `(begin 1 2)`).Equals(v.NewInteger(2)))
}
