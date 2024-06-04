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
	value := v.NewLambda(nil, []*v.Value{
		valueutil.FromSlice([]*v.Value{v.NewSymbol("setq"), v.NewSymbol("foo"), v.NewInteger(42)}),
		v.NewSymbol("foo"),
	},
		nil)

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
	assert.False(t, v.NewFunction(nil).Equals(v.NewFunction(nil)))
}

func TestValueIsInteger(t *testing.T) {
	val, ok := v.NewInteger(42).IsInteger()
	assert.Equal(t, true, ok)
	assert.Equal(t, int64(42), val)

	_, ok = v.NewNil().IsInteger()
	assert.Equal(t, false, ok)
}

func TestValueIsSymbol(t *testing.T) {
	val, ok := v.NewSymbol("foo").IsSymbol()
	assert.Equal(t, true, ok)
	assert.Equal(t, "foo", val)

	_, ok = v.NewNil().IsSymbol()
	assert.Equal(t, false, ok)
}

func TestValueIsCons(t *testing.T) {
	val, ok := v.NewCons(v.NewNil(), v.NewNil()).IsCons()
	assert.Equal(t, true, ok)
	assert.True(t, val.Car.Equals(v.NewNil()))

	_, ok = v.NewNil().IsCons()
	assert.Equal(t, false, ok)
}

func TestValueIsFunction(t *testing.T) {
	_, ok := v.NewFunction(nil).IsFunction()
	assert.Equal(t, true, ok)

	_, ok = v.NewNil().IsFunction()
	assert.Equal(t, false, ok)
}

func TestValueIsNil(t *testing.T) {
	ok := v.NewNil().IsNil()
	assert.Equal(t, true, ok)

	ok = v.NewInteger(1).IsNil()
	assert.Equal(t, false, ok)
}

func TestValueIsTrue(t *testing.T) {
	ok := v.NewTrue().IsTrue()
	assert.Equal(t, true, ok)

	ok = v.NewNil().IsTrue()
	assert.Equal(t, false, ok)
}

func TestValueIsString(t *testing.T) {
	val, ok := v.NewString("bar").IsString()
	assert.Equal(t, true, ok)
	assert.Equal(t, "bar", val)

	_, ok = v.NewNil().IsString()
	assert.Equal(t, false, ok)
}

func TestValueIsLambda(t *testing.T) {
	_, ok := v.NewLambda(nil, nil, nil).IsLambda()
	assert.Equal(t, true, ok)

	_, ok = v.NewNil().IsLambda()
	assert.Equal(t, false, ok)
}

func TestValueAsInteger(t *testing.T) {
	assert.Equal(t, int64(42), v.NewInteger(42).AsInteger())

	assert.Panics(t, func() {
		v.NewNil().AsInteger()
	})
}

func TestValueAsSymbol(t *testing.T) {
	assert.Equal(t, "foo", v.NewSymbol("foo").AsSymbol())

	assert.Panics(t, func() {
		v.NewNil().AsSymbol()
	})
}

func TestValueAsCons(t *testing.T) {
	cons := v.NewCons(v.NewInteger(1), v.NewInteger(2)).AsCons()
	assert.True(t, cons.Car.Equals(v.NewInteger(1)))
	assert.True(t, cons.Cdr.Equals(v.NewInteger(2)))

	assert.Panics(t, func() {
		v.NewNil().AsCons()
	})
}

func TestValueAsFunction(t *testing.T) {
	assert.NotPanics(t, func() {
		v.NewFunction(nil).
			AsFunction()
	})

	assert.Panics(t, func() {
		v.NewNil().AsFunction()
	})
}

func TestValueAsString(t *testing.T) {
	assert.Equal(t, "foo", v.NewString("foo").AsString())

	assert.Panics(t, func() {
		v.NewNil().AsString()
	})
}

func TestValueAsLambda(t *testing.T) {
	assert.NotPanics(t, func() {
		v.NewLambda(nil, nil, nil).AsLambda()
	})

	assert.Panics(t, func() {
		v.NewNil().AsLambda()
	})
}

func TestPrettyPrint(t *testing.T) {
	assert.Equal(
		t,
		`("12345678901234567890"
 ("12345678901234567890"
  "12345678901234567890"
  "12345678901234567890"
  "12345678901234567890"
  ("12345678901234567890" "12345678901234567890" "12345678901234567890"))
 (a----b----c----d----e----f----g----h----
  . a----b----c----d----e----f----g----h----))`,
		valueutil.FromSlice([]*v.Value{
			v.NewString("12345678901234567890"),
			valueutil.FromSlice([]*v.Value{
				v.NewString("12345678901234567890"),
				v.NewString("12345678901234567890"),
				v.NewString("12345678901234567890"),
				v.NewString("12345678901234567890"),
				valueutil.FromSlice([]*v.Value{
					v.NewString("12345678901234567890"),
					v.NewString("12345678901234567890"),
					v.NewString("12345678901234567890"),
				}),
			}),
			v.NewCons(
				v.NewSymbol("a----b----c----d----e----f----g----h----"),
				v.NewSymbol("a----b----c----d----e----f----g----h----"),
			),
		}).PrettyPrint(),
	)
}
