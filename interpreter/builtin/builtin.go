package builtin

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

var Functions map[string]*v.Value = map[string]*v.Value{
	"print":      v.NewFunction(Print),
	"=":          v.NewFunction(Equals),
	"+":          v.NewFunction(Add),
	"-":          v.NewFunction(Sub),
	"*":          v.NewFunction(Mul),
	"input":      v.NewFunction(Input),
	"to-integer": v.NewFunction(ToInteger),
	"to-string":  v.NewFunction(ToString),
	"cons":       v.NewFunction(Cons),
	"car":        v.NewFunction(Car),
	"cdr":        v.NewFunction(Cdr),
	"<":          v.NewFunction(LessThan),
	"<=":         v.NewFunction(LessThanOrEqualTo),
	"typeof":     v.NewFunction(TypeOf),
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
	nToMArg    = "too few or many arguments (%v..%v argument(s) required)"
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
	if len(args) < 2 {
		return v.NewTrue(), nil
	}

	lhs := args[0]
	for _, rhs := range args[1:] {
		if !lhs.Equals(rhs) {
			return v.NewNil(), nil
		}
	}

	return v.NewTrue(), nil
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

func Input(args []*v.Value) (*v.Value, error) {
	prompt := ""
	if len(args) == 1 {
		if err := typeCheck(args[0], v.String); err != nil {
			return nil, err
		}
		prompt, _ = args[0].IsString()
	} else if 1 < len(args) {
		return nil, fmt.Errorf(nToMArg, 0, 1)
	}
	fmt.Fprint(os.Stdout, prompt)
	r := bufio.NewReader(os.Stdin)
	s, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	return v.NewString(strings.TrimSpace(s)), nil
}

func ToInteger(args []*v.Value) (*v.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf(justNArg, 1)
	}
	value := args[0]
	if err := typeCheck(value, v.String); err != nil {
		return nil, err
	}
	str, _ := value.IsString()
	parsed, err := strconv.ParseInt(str, 10, 64)
	return v.NewInteger(parsed), err
}

func ToString(args []*v.Value) (*v.Value, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf(nOrMoreArg, 1)
	}

	buf := ""
	for _, a := range args {
		var s string
		if value, ok := a.IsString(); ok {
			s = value
		} else {
			s = a.String()
		}

		buf += " " + s
	}
	return v.NewString(buf[1:]), nil
}

func Cons(args []*v.Value) (*v.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf(justNArg, 2)
	}

	return v.NewCons(args[0], args[1]), nil
}

func Car(args []*v.Value) (*v.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf(justNArg, 1)
	}

	return valueutil.Car(args[0])
}

func Cdr(args []*v.Value) (*v.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf(justNArg, 1)
	}

	return valueutil.Cdr(args[0])
}

func LessThan(args []*v.Value) (*v.Value, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf(nOrMoreArg, 2)
	}

	lhs := int64(-9223372036854775808)

	for _, rhsV := range args {
		rhs, ok := rhsV.IsInteger()
		if !ok {
			return nil, fmt.Errorf("%v is not Integer", rhs)
		}

		if lhs >= rhs {
			return v.NewNil(), nil
		}
		lhs = rhs
	}

	return v.NewTrue(), nil
}

func LessThanOrEqualTo(args []*v.Value) (*v.Value, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf(nOrMoreArg, 2)
	}

	lhs := int64(-9223372036854775808)

	for _, rhsV := range args {
		rhs, ok := rhsV.IsInteger()
		if !ok {
			return nil, fmt.Errorf("%v is not Integer", rhs)
		}

		if lhs > rhs {
			return v.NewNil(), nil
		}
		lhs = rhs
	}

	return v.NewTrue(), nil
}

func TypeOf(args []*v.Value) (*v.Value, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf(justNArg, 1)
	}

	return v.NewSymbol(args[0].Type().String()), nil
}
