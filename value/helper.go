package value

import "fmt"

func (v *Value) IsTruthy() bool {
	return v.type_ != Nil
}

func (v *Value) Car() (*Value, error) {
	cons, err := v.ExpectCons()
	if err != nil {
		return nil, err
	}

	return cons.Car, nil
}

func (v *Value) Cdr() (*Value, error) {
	cons, err := v.ExpectCons()
	if err != nil {
		return nil, err
	}

	return cons.Cdr, nil
}

func (v *Value) ToSlice() ([]*Value, error) {
	result := []*Value{}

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

func FromSlice(slice []*Value) *Value {
	head := NewNil()

	for i := len(slice) - 1; 0 <= i; i-- {
		head = NewCons(slice[i], head)
	}

	return head
}

func FromBool(value bool) *Value {
	if value {
		return NewTrue()
	} else {
		return NewNil()
	}
}
