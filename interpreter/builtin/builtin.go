package builtin

import (
	"fmt"

	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

var Functions map[string]*v.Value = map[string]*v.Value{
	"print":  v.NewFunction(Print),
	"equals": v.NewFunction(Equals),
}

func Print(args []*v.Value) (*v.Value, error) {
	bytes := 0

	for _, a := range args {
		n, err := fmt.Println(a.String())
		if err != nil {
			return nil, err
		}
		bytes += n
	}

	return v.NewInteger(int64(bytes)), nil
}

func Equals(args []*v.Value) (*v.Value, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("equals requires 2 arguments: %v", args)
	}

	return valueutil.FromBool(args[0].Equals(args[1])), nil
}
