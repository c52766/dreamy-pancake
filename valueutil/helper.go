package valueutil

import (
	"fmt"

	"github.com/c52766/dreamy-pancake/value"
)

func IsTruthy(v *value.Value) bool {
	return !v.IsNil()
}

func Car(v *value.Value) (*value.Value, error) {
	cons, ok := v.IsCons()
	if !ok {
		return nil, fmt.Errorf("not a dot pair: %v", v)
	}

	return cons.Car, nil
}

func Cdr(v *value.Value) (*value.Value, error) {
	cons, ok := v.IsCons()
	if !ok {
		return nil, fmt.Errorf("not a dot pair: %v", v)
	}

	return cons.Cdr, nil
}

// IntoSliceの利用を考えてください。
func ToSlice(v *value.Value) ([]*value.Value, error) {
	result := []*value.Value{}

	for !v.IsNil() {
		cons, ok := v.IsCons()
		if !ok {
			return nil, fmt.Errorf("invalid list: %v", v)
		}

		result = append(result, cons.Car)

		v = cons.Cdr
	}

	return result, nil
}

func IntoSlice(v *value.Value) (cars []*value.Value, finalCdr *value.Value) {
	result := []*value.Value{}

	for {
		cons, ok := v.IsCons()
		if !ok {
			return result, v
		}

		result = append(result, cons.Car)

		v = cons.Cdr
	}
}

func FromSlice(slice []*value.Value) *value.Value {
	head := value.NewNil()

	for i := len(slice) - 1; 0 <= i; i-- {
		head = value.NewCons(slice[i], head)
	}

	return head
}

func FromBool(b bool) *value.Value {
	if b {
		return value.NewTrue()
	} else {
		return value.NewNil()
	}
}

func match(pattern, value_ *value.Value, dst map[string]*value.Value) error {
	const ERROR = "value %v does not match to pattern %v"

	switch pattern.Type() {
	case value.Integer, value.Function, value.Nil,
		value.True, value.String, value.Lambda:
		if value_.Equals(pattern) {
			return nil
		} else {
			return fmt.Errorf(ERROR, value_, pattern)
		}

	case value.Cons:
		pcons := pattern.AsCons()
		vcons, ok := value_.IsCons()
		if !ok {
			return fmt.Errorf(ERROR, value_, pattern)
		}

		if err := match(pcons.Car, vcons.Car, dst); err != nil {
			return err
		}
		return match(pcons.Cdr, vcons.Cdr, dst)

	case value.Symbol:
		name := pattern.AsSymbol()
		if name != "_" {
			dst[name] = value_
		}
		return nil

	default:
		panic(fmt.Sprintf("%v %v", pattern, value_))
	}
}

func Match(pattern, value_ *value.Value) (map[string]*value.Value, error) {
	dst := make(map[string]*value.Value)
	err := match(pattern, value_, dst)
	if err == nil {
		return dst, nil
	} else {
		return nil, fmt.Errorf("matching %v to %v: %w", value_, pattern, err)
	}
}

func IsNilTerminated(list *value.Value) bool {
	switch list.Type() {
	case value.Cons:
		return IsNilTerminated(list.AsCons().Cdr)

	case value.Nil:
		return true

	default:
		return false
	}
}
