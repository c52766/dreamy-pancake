package builtin

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"

	tc "github.com/c52766/dreamy-pancake/typechecker"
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
	"split":      v.NewFunction(Split),
	"join":       v.NewFunction(Join),
	"find":       v.NewFunction(Find),
	"starts":     v.NewFunction(Starts),
	"ends":       v.NewFunction(Ends),
	"rand":       v.NewFunction(Rand),
	"pretty":     v.NewFunction(Pretty),
	"pp":         v.NewFunction(PP),
	"list":       v.NewFunction(List),
	"begin":      v.NewFunction(Begin),
}

func Print(args *v.Value) (*v.Value, error) {
	values, _ := valueutil.IntoSlice(args)
	bytes := 0

	for _, a := range values {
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

func Equals(args *v.Value) (*v.Value, error) {
	pred := tc.All(tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)

	if len(slice) < 2 {
		return v.NewTrue(), nil
	}

	lhs := slice[0]
	for _, rhs := range slice[1:] {
		if !lhs.Equals(rhs) {
			return v.NewNil(), nil
		}
	}

	return v.NewTrue(), nil
}

func Add(args *v.Value) (*v.Value, error) {
	pred := tc.All(tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	sum := int64(0)
	for args.Type() == v.Cons {
		cons := args.AsCons()
		sum += cons.Car.AsInteger()
		args = cons.Cdr
	}

	return v.NewInteger(sum), nil
}

func Sub(args *v.Value) (*v.Value, error) {
	pred := tc.AtLeast(1, tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	first := slice[0].AsInteger()

	if len(slice) == 1 {
		return v.NewInteger(-first), nil
	}

	for _, a := range slice[1:] {
		first -= a.AsInteger()
	}
	return v.NewInteger(first), nil
}

func Mul(args *v.Value) (*v.Value, error) {
	pred := tc.All(tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	product := int64(1)
	for args.Type() == v.Cons {
		cons := args.AsCons()
		product *= cons.Car.AsInteger()
		args = cons.Cdr
	}

	return v.NewInteger(product), nil
}

func Input(args *v.Value) (*v.Value, error) {
	pred := tc.OneOf(tc.Just(v.Nil), tc.List(tc.Just(v.String)))
	idx, err := pred(args)
	if err != nil {
		return nil, err
	}

	prompt := ""
	if idx == 1 {
		prompt = args.AsCons().Car.AsString()
	}

	fmt.Fprint(os.Stdout, prompt)
	r := bufio.NewReader(os.Stdin)
	s, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	return v.NewString(strings.TrimSpace(s)), nil
}

func ToInteger(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String))
	if err := pred(args); err != nil {
		return nil, err
	}

	parsed, err := strconv.ParseInt(
		args.AsCons().Car.AsString(),
		10,
		64,
	)
	if err != nil {
		return nil, err
	}
	return v.NewInteger(parsed), nil
}

func ToString(args *v.Value) (*v.Value, error) {
	pred := tc.AtLeast(1, tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	buf := ""
	for args.Type() == v.Cons {
		cons := args.AsCons()

		var s string
		if value, ok := cons.Car.IsString(); ok {
			s = value
		} else {
			s = cons.Car.String()
		}

		buf += " " + s
		args = cons.Cdr
	}
	return v.NewString(buf[1:]), nil
}

func Cons(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Any, tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	car := args.AsCons().Car
	cdr := args.AsCons().Cdr.AsCons().Car

	return v.NewCons(car, cdr), nil
}

func Car(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.Cons))
	if err := pred(args); err != nil {
		return nil, err
	}

	return args.AsCons().Car.AsCons().Car, nil
}

func Cdr(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.Cons))
	if err := pred(args); err != nil {
		return nil, err
	}

	return args.AsCons().Car.AsCons().Cdr, nil
}

func LessThan(args *v.Value) (*v.Value, error) {
	pred := tc.AtLeast(2, tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	lhs := int64(-9223372036854775808)

	for args.Type() == v.Cons {
		cons := args.AsCons()
		rhs := cons.Car.AsInteger()

		if lhs >= rhs {
			return v.NewNil(), nil
		}

		lhs = rhs
		args = cons.Cdr
	}

	return v.NewTrue(), nil
}

func LessThanOrEqualTo(args *v.Value) (*v.Value, error) {
	pred := tc.AtLeast(2, tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	lhs := int64(-9223372036854775808)

	for args.Type() == v.Cons {
		cons := args.AsCons()
		rhs := cons.Car.AsInteger()

		if lhs > rhs {
			return v.NewNil(), nil
		}

		lhs = rhs
		args = cons.Cdr
	}

	return v.NewTrue(), nil
}

func TypeOf(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	return v.NewSymbol(args.AsCons().Car.Type().String()), nil
}

func Split(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String), tc.Just(v.String))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	separator := slice[0].AsString()
	str := slice[1].AsString()

	strings := strings.Split(str, separator)
	values := []*v.Value{}
	for _, s := range strings {
		values = append(values, v.NewString(s))
	}

	return valueutil.FromSlice(values), nil
}

func Join(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String), tc.All(tc.Just(v.String)))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	joiner := slice[0].AsString()
	strs := slice[1]

	buf := ""
	for {
		cons, ok := strs.IsCons()
		if !ok {
			break
		}
		buf += cons.Car.AsString()

		strs = cons.Cdr
		if strs.Type() != v.Cons {
			break
		}

		buf += joiner
	}

	return v.NewString(buf), nil
}

func Find(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String), tc.Just(v.String))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	pattern := slice[0].AsString()
	str := slice[1].AsString()

	return v.NewInteger(int64(strings.Index(str, pattern))), nil
}

func Starts(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String), tc.Just(v.String))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	pattern := slice[0].AsString()
	str := slice[1].AsString()

	if strings.HasPrefix(str, pattern) {
		return v.NewTrue(), nil
	}

	return v.NewNil(), nil
}

func Ends(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.String), tc.Just(v.String))
	if err := pred(args); err != nil {
		return nil, err
	}

	slice, _ := valueutil.IntoSlice(args)
	pattern := slice[0].AsString()
	str := slice[1].AsString()

	if strings.HasSuffix(str, pattern) {
		return v.NewTrue(), nil
	}

	return v.NewNil(), nil
}

func Rand(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Just(v.Integer))
	if err := pred(args); err != nil {
		return nil, err
	}

	max := args.AsCons().Car.AsInteger()
	return v.NewInteger(int64(rand.Int63n(max))), nil
}

func Pretty(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	return v.NewString(args.AsCons().Car.PrettyPrint()), nil
}

func PP(args *v.Value) (*v.Value, error) {
	pred := tc.List(tc.Any)
	if err := pred(args); err != nil {
		return nil, err
	}

	return Print(
		v.NewCons(
			v.NewString(args.AsCons().Car.PrettyPrint()),
			v.NewNil(),
		),
	)
}

func List(args *v.Value) (*v.Value, error) {
	return args, nil
}

func Begin(args *v.Value) (*v.Value, error) {
	result := v.NewNil()

	for {
		cons, ok := args.IsCons()
		if !ok {
			return result, nil
		}

		result = cons.Car
		args = cons.Cdr
	}
}
