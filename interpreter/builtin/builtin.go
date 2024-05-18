package builtin

import (
	"fmt"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

var Functions map[string]*v.Value = map[string]*v.Value{
	"print": v.NewFunction(Print),
	"=":     v.NewFunction(Equals),
	"+":     v.NewFunction(Add),
	"-":     v.NewFunction(Sub),
	"*":     v.NewFunction(Mul),
}

func typeCheck(value *v.Value, type_ v.Type) error {
	if value.Type() == type_ {
		return nil
	} else {
		return fmt.Errorf("%v is not %v", value, type_)
	}
}

const (
	justNArg   = "too few or many arguments (%v argument(s) required)"
	nOrMoreArg = "too few arguments (%v or more argument(s) required)"
)

func Print(args []*v.Value) (*v.Value, error) {
	bytes := 0

	for _, a := range args {
		var s string
		if value, ok := a.IsString(); ok {
			s = value
		} else {
			s = a.String()
		}
		n, err := fmt.Println(s)

		if err != nil {
			return nil, err
		}
		bytes += n
	}

	return v.NewInteger(int64(bytes)), nil
}

func Equals(args []*v.Value) (*v.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf(justNArg, 2)
	}

	return valueutil.FromBool(args[0].Equals(args[1])), nil
}

func Add(args []*v.Value) (*v.Value, error) {
	sum := int64(0)
	for _, a := range args {
		if err := typeCheck(args[0], v.Integer); err != nil {
			return nil, err
		}
		i, _ := a.IsInteger()
		sum += i
	}
	return v.NewInteger(sum), nil
}

func Sub(args []*v.Value) (*v.Value, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf(nOrMoreArg, 1)
	}

	if err := typeCheck(args[0], v.Integer); err != nil {
		return nil, err
	}
	first, _ := args[0].IsInteger()

	if len(args) == 1 {
		return v.NewInteger(-first), nil
	}

	for _, a := range args[1:] {
		if err := typeCheck(a, v.Integer); err != nil {
			return nil, err
		}
		i, _ := a.IsInteger()
		first -= i
	}
	return v.NewInteger(first), nil
}

func Mul(args []*v.Value) (*v.Value, error) {
	product := int64(1)
	for _, a := range args {
		if err := typeCheck(a, v.Integer); err != nil {
			return nil, err
		}
		i, _ := a.IsInteger()
		product *= i
	}
	return v.NewInteger(product), nil
}
