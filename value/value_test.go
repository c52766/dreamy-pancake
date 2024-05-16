package value_test

import (
	"testing"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/stretchr/testify/assert"
)

func TestValueStringSymbol(t *testing.T) {
	value := v.NewSymbol("foo")

	assert.Equal(t, "foo", value.String())
}

func TestValueStringInteger(t *testing.T) {
	value := v.NewInteger(42)

	assert.Equal(t, "42", value.String())
}

func TestValueStringCons(t *testing.T) {
	value := v.NewCons(
		v.NewInteger(1),
		v.NewInteger(2),
	)

	assert.Equal(t, "(1 . 2)", value.String())
}

func TestValueStringList(t *testing.T) {
	value := v.NewCons(
		v.NewSymbol("foo"),
		v.NewCons(
			v.NewInteger(42),
			v.NewNil(),
		),
	)

	assert.Equal(t, "(foo 42)", value.String())
}

func TestValueEquals(t *testing.T) {
	// true
	assert.True(t, v.NewInteger(1).Equals(v.NewInteger(1)))
	assert.True(t, v.NewSymbol("a").Equals(v.NewSymbol("a")))
	assert.True(t, v.NewNil().Equals(v.NewNil()))
	assert.True(t, v.NewCons(v.NewInteger(1), v.NewInteger(2)).Equals(v.NewCons(v.NewInteger(1), v.NewInteger(2))))

	// false
	assert.False(t, v.NewInteger(1).Equals(v.NewInteger(2)))
	assert.False(t, v.NewSymbol("a").Equals(v.NewSymbol("b")))
	assert.False(t, v.NewInteger(1).Equals(v.NewSymbol("a")))
	fn := func(v []*v.Value) *v.Value { return v[0] }
	assert.False(t, v.NewFunction(fn).Equals(v.NewFunction(fn)))
}

func TestValueCar(t *testing.T) {
	value := v.NewCons(v.NewInteger(1), v.NewNil())

	val, e := value.Car()
	assert.Equal(t, nil, e)
	assert.True(t, val.Equals(v.NewInteger(1)))
}

func TestValueCdr(t *testing.T) {
	value := v.NewCons(v.NewInteger(1), v.NewNil())

	val, e := value.Cdr()
	assert.Equal(t, nil, e)
	assert.True(t, val.Equals(v.NewNil()))
}

func TestValueCarError(t *testing.T) {
	value := v.NewInteger(2)

	_, e := value.Car()
	assert.NotEqual(t, nil, e)
}

func TestValueCdrError(t *testing.T) {
	value := v.NewInteger(2)

	_, e := value.Cdr()
	assert.NotEqual(t, nil, e)
}

func TestValueToSlice(t *testing.T) {
	list := v.NewCons(v.NewInteger(42), v.NewNil())
	slice, err := list.ToSlice()
	assert.Equal(t, nil, err)
	assert.Equal(t, 1, len(slice))
	assert.True(t, slice[0].Equals(v.NewInteger(42)))

	// invalid list
	list = v.NewCons(v.NewInteger(42), v.NewInteger(42))
	_, err = list.ToSlice()
	assert.NotEqual(t, nil, err)
}

func TestFromSlice(t *testing.T) {
	slice := []*v.Value{v.NewInteger(1), v.NewInteger(2)}
	list := v.FromSlice(slice)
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
