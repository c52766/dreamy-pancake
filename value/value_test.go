package value_test

import (
	"testing"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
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

func TestValueStringString(t *testing.T) {
	value := v.NewString("hogehoge")

	assert.Equal(t, `"hogehoge"`, value.String())
}

func TestValueStringStringWithDoubleQuote(t *testing.T) {
	value := v.NewString(`hoge"hoge`)

	assert.Equal(t, `"hoge\"hoge"`, value.String())
}

func TestValueLambdaString(t *testing.T) {
	value := v.NewLambda([]string{}, []*v.Value{
		valueutil.FromSlice([]*v.Value{v.NewSymbol("setq"), v.NewSymbol("foo"), v.NewInteger(42)}),
		v.NewSymbol("foo"),
	})

	assert.Equal(t, `<lambda>`, value.String())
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
	fn := func(v []*v.Value) (*v.Value, error) { return v[0], nil }
	assert.False(t, v.NewFunction(fn).Equals(v.NewFunction(fn)))
}
