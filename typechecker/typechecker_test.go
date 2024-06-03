package typechecker_test

import (
	"testing"

	tc "github.com/c52766/dreamy-pancake/typechecker"
	vp "github.com/c52766/dreamy-pancake/value"
	"github.com/stretchr/testify/assert"
)

func TestJust(t *testing.T) {
	pred := tc.Just(vp.Integer)
	assert.Nil(t, pred(vp.NewInteger(42)))
	assert.NotNil(t, pred(vp.NewSymbol("foo")))

	pred = tc.Just(vp.Cons)
	assert.Nil(t, pred(vp.NewCons(nil, nil)))
	assert.NotNil(t, pred(vp.NewNil()))
}

func TestCons(t *testing.T) {
	pred := tc.Cons(tc.Just(vp.Integer), tc.Just(vp.Symbol))

	assert.Nil(t, pred(vp.NewCons(vp.NewInteger(42), vp.NewSymbol("foo"))))
	assert.NotNil(t, pred(vp.NewCons(vp.NewTrue(), vp.NewSymbol("foo"))))
	assert.NotNil(t, pred(vp.NewCons(vp.NewInteger(42), vp.NewTrue())))
	assert.NotNil(t, pred(vp.NewCons(vp.NewTrue(), vp.NewTrue())))
}

func TestAll(t *testing.T) {
	pred := tc.All(tc.Just(vp.String))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewCons(
			vp.NewString("bar"),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewString("foo")))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewString("bar"),
	)))
}

func TestNonNilAll(t *testing.T) {
	pred := tc.NonNilAll(tc.Just(vp.True), tc.Just(vp.String))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewCons(
			vp.NewString("bar"),
			vp.NewTrue(),
		),
	)))
	assert.NotNil(t, pred(vp.NewString("foo")))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewString("bar"),
	)))
}

func TestAtLeast(t *testing.T) {
	pred := tc.AtLeast(1, tc.Just(vp.Integer))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(1),
		vp.NewNil(),
	)))
	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(1),
		vp.NewCons(
			vp.NewInteger(2),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewInteger(42)))
	assert.NotNil(t, pred(vp.NewNil()))
}

func TestNonNilAtLeast(t *testing.T) {
	pred := tc.NonNilAtLeast(1, tc.Just(vp.True), tc.Just(vp.Integer))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(1),
		vp.NewTrue(),
	)))
	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(1),
		vp.NewCons(
			vp.NewInteger(2),
			vp.NewTrue(),
		),
	)))
	assert.NotNil(t, pred(vp.NewInteger(42)))
	assert.NotNil(t, pred(vp.NewTrue()))
}

func TestList(t *testing.T) {
	pred := tc.List(tc.Just(vp.Integer), tc.Just(vp.String))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewString("foo"),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewString("foo")))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewString("bar"),
	)))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewInteger(42),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewString("foo"),
			vp.NewString("bar"),
		),
	)))
}

func TestNonNilList(t *testing.T) {
	pred := tc.NonNilList(tc.Just(vp.True), tc.Just(vp.Integer), tc.Just(vp.String))

	assert.Nil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewString("foo"),
			vp.NewTrue(),
		),
	)))
	assert.NotNil(t, pred(vp.NewString("foo")))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewString("foo"),
		vp.NewString("bar"),
	)))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewInteger(42),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewString("foo"),
			vp.NewNil(),
		),
	)))
	assert.NotNil(t, pred(vp.NewCons(
		vp.NewInteger(42),
		vp.NewCons(
			vp.NewString("foo"),
			vp.NewString("bar"),
		),
	)))
}

func TestOneOf(t *testing.T) {
	pred := tc.OneOf(tc.Just(vp.Integer), tc.Just(vp.Symbol))

	index, err := pred(vp.NewInteger(42))
	assert.Nil(t, err)
	assert.Equal(t, 0, index)

	index, err = pred(vp.NewSymbol("foo"))
	assert.Nil(t, err)
	assert.Equal(t, 1, index)

	_, err = pred(vp.NewFunction(nil))
	assert.NotNil(t, err)
}
