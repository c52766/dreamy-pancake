package value

import (
	"errors"
	"fmt"
	"strconv"
)

type Type int

const (
	// .Value は int64
	Integer Type = iota
	// .Value は string
	Symbol
	// .Value は value.ConsCell
	Cons
	// .Value は value.FunctionAlias
	Function
	// .Value は空
	Nil
)

type Value struct {
	type_ Type
	value any
}

type ConsCell struct {
	Car *Value
	Cdr *Value
}

type FunctionValue = func([]*Value) *Value

func NewInteger(value int64) *Value {
	return &Value{type_: Integer, value: value}
}

func NewSymbol(value string) *Value {
	return &Value{type_: Symbol, value: value}
}

func NewCons(car *Value, cdr *Value) *Value {
	return &Value{type_: Cons, value: ConsCell{Car: car, Cdr: cdr}}
}

func NewFunction(value FunctionValue) *Value {
	return &Value{type_: Function, value: value}
}

func NewNil() *Value {
	return &Value{type_: Nil}
}

func (v *Value) Type() Type {
	return v.type_
}

func (v *Value) Value() any {
	return v.value
}

func (v *Value) String() string {
	switch v.type_ {
	case Integer:
		return strconv.FormatInt(v.value.(int64), 10)

	case Symbol:
		return v.value.(string)

	case Function:
		return "<function>"

	case Nil:
		return "<nil>"

	case Cons:
		head, _ := v.ExpectCons()
		buf := "(" + head.Car.String()

		for {
			if err := head.Cdr.ExpectNil(); err == nil {
				return buf + ")"
			}
			cons, err := head.Cdr.ExpectCons()
			if err != nil {
				return buf + " . " + head.Cdr.String() + ")"
			}
			buf += " " + cons.Car.String()
			head = cons
		}
	}

	panic(fmt.Sprintf("invalid _Type value %v", v.type_))
}

func (v *Value) ExpectInteger() (int64, error) {
	if v.type_ != Integer {
		return 0, errors.New("not Integer")
	}

	return v.value.(int64), nil
}

func (v *Value) ExpectSymbol() (string, error) {
	if v.type_ != Symbol {
		return "", errors.New("not Symbol")
	}

	return v.value.(string), nil
}

func (v *Value) ExpectCons() (ConsCell, error) {
	if v.type_ != Cons {
		return ConsCell{}, errors.New("not Cons")
	}

	return v.value.(ConsCell), nil
}

func (v *Value) ExpectFunction() (FunctionValue, error) {
	if v.type_ != Function {
		return nil, errors.New("not Function")
	}

	return v.value.(FunctionValue), nil
}

func (v *Value) ExpectNil() error {
	if v.type_ != Nil {
		return errors.New("not Nil")
	}

	return nil
}

func (lhs *Value) Equals(rhs *Value) bool {
	if lhs.type_ != rhs.type_ {
		return false
	}

	if lhs.type_ == Function {
		// Goでは関数型の比較ができない
		return false
	}

	if lhs.type_ == Cons {
		l, _ := lhs.ExpectCons()
		r, _ := rhs.ExpectCons()
		return l.Car.Equals(r.Car) && l.Cdr.Equals(r.Cdr)
	}

	return lhs.value == rhs.value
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
