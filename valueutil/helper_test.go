package valueutil_test

import (
	"testing"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
	"github.com/stretchr/testify/assert"
)

func TestValueCar(t *testing.T) {
	value := v.NewCons(v.NewInteger(1), v.NewNil())

	val, e := valueutil.Car(value)
	assert.Equal(t, nil, e)
	assert.True(t, val.Equals(v.NewInteger(1)))
}

func TestValueCdr(t *testing.T) {
	value := v.NewCons(v.NewInteger(1), v.NewNil())

	val, e := valueutil.Cdr(value)
	assert.Equal(t, nil, e)
	assert.True(t, val.Equals(v.NewNil()))
}

func TestValueCarError(t *testing.T) {
	value := v.NewInteger(2)

	_, e := valueutil.Car(value)
	assert.NotEqual(t, nil, e)
}

func TestValueCdrError(t *testing.T) {
	value := v.NewInteger(2)

	_, e := valueutil.Cdr(value)
	assert.NotEqual(t, nil, e)
}

func TestValueToSlice(t *testing.T) {
	list := v.NewCons(v.NewInteger(42), v.NewNil())
	slice, err := valueutil.ToSlice(list)
	assert.Equal(t, nil, err)
	assert.Equal(t, 1, len(slice))
	assert.True(t, slice[0].Equals(v.NewInteger(42)))

	// invalid list
	list = v.NewCons(v.NewInteger(42), v.NewInteger(42))
	_, err = valueutil.ToSlice(list)
	assert.NotEqual(t, nil, err)
}

func TestFromSlice(t *testing.T) {
	slice := []*v.Value{v.NewInteger(1), v.NewInteger(2)}
	list := valueutil.FromSlice(slice)
	assert.True(t, list.Equals(
		v.NewCons(
			v.NewInteger(1),
			v.NewCons(
				v.NewInteger(2),
				v.NewNil(),
			),
		),
	))
}

func TestFromSliceWithTerminal(t *testing.T) {
	slice := []*v.Value{v.NewInteger(1), v.NewInteger(2)}
	list := valueutil.FromSliceWithTerminal(slice, v.NewInteger(3))
	assert.True(t, list.Equals(
		v.NewCons(
			v.NewInteger(1),
			v.NewCons(
				v.NewInteger(2),
				v.NewInteger(3),
			),
		),
	))
}

func TestIntoSlice(t *testing.T) {
	list := v.NewCons(
		v.NewInteger(1),
		v.NewCons(
			v.NewInteger(2),
			v.NewNil(),
		),
	)
	l, f := valueutil.IntoSlice(list)
	assert.Equal(t, len(l), 2)
	assert.True(t, l[0].Equals(v.NewInteger(1)))
	assert.True(t, l[1].Equals(v.NewInteger(2)))
	assert.True(t, f.Equals(v.NewNil()))

	// '(1 2 . 3)
	list = v.NewCons(
		v.NewInteger(1),
		v.NewCons(
			v.NewInteger(2),
			v.NewInteger(3),
		),
	)
	l, f = valueutil.IntoSlice(list)
	assert.Equal(t, len(l), 2)
	assert.True(t, l[0].Equals(v.NewInteger(1)))
	assert.True(t, l[1].Equals(v.NewInteger(2)))
	assert.True(t, f.Equals(v.NewInteger(3)))
}

func TestMatch(t *testing.T) {
	m, err := valueutil.Match(v.NewSymbol("foo"), v.NewInteger(42))
	assert.Nil(t, err)
	assert.True(t, m["foo"].Equals(v.NewInteger(42)))

	_, err = valueutil.Match(v.NewInteger(42), v.NewInteger(42))
	assert.Nil(t, err)

	_, err = valueutil.Match(v.NewNil(), v.NewNil())
	assert.Nil(t, err)

	_, err = valueutil.Match(v.NewString("str"), v.NewInteger(42))
	assert.NotNil(t, err)

	_, err = valueutil.Match(v.NewFunction(nil), v.NewFunction(nil))
	assert.NotNil(t, err)

	_, err = valueutil.Match(v.NewLambda(nil, nil, nil), v.NewLambda(nil, nil, nil))
	assert.NotNil(t, err)

	m, err = valueutil.Match(
		v.NewCons(v.NewSymbol("foo"), v.NewSymbol("bar")),
		v.NewCons(v.NewInteger(1), v.NewInteger(2)),
	)
	assert.Nil(t, err)
	assert.True(t, m["foo"].Equals(v.NewInteger(1)))
	assert.True(t, m["bar"].Equals(v.NewInteger(2)))

	m, err = valueutil.Match(v.NewSymbol("_"), v.NewInteger(42))
	assert.Nil(t, err)
	assert.Equal(t, 0, len(m))
}

func TestIsNilTerminated(t *testing.T) {
	assert.True(t, valueutil.IsNilTerminated(v.NewNil()))

	assert.True(t, valueutil.IsNilTerminated(
		v.NewCons(
			v.NewTrue(),
			v.NewCons(
				v.NewTrue(),
				v.NewNil(),
			),
		),
	))

	assert.False(t, valueutil.IsNilTerminated(v.NewTrue()))
}
