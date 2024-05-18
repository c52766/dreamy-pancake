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
