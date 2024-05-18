package valueutil

import (
	"fmt"

	"github.com/c52766/dreamy-pancake/value"
)

func IsTruthy(v *value.Value) bool {
	return v.ExpectNil() == nil
}

func Car(v *value.Value) (*value.Value, error) {
	cons, err := v.ExpectCons()
	if err != nil {
		return nil, err
	}

	return cons.Car, nil
}

func Cdr(v *value.Value) (*value.Value, error) {
	cons, err := v.ExpectCons()
	if err != nil {
		return nil, err
	}

	return cons.Cdr, nil
}

func ToSlice(v *value.Value) ([]*value.Value, error) {
	result := []*value.Value{}

	for v.ExpectNil() != nil {
		cons, err := v.ExpectCons()
		if err != nil {
			return nil, fmt.Errorf("invalid list: %w", err)
		}

		result = append(result, cons.Car)

		v = cons.Cdr
	}

	return result, nil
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
