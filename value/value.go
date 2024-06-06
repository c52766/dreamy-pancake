package value

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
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
	// .Value は空
	True
	// .Value は string
	String
	// .Value は LambdaValue
	Lambda
)

func (t Type) String() string {
	switch t {
	case Integer:
		return "Integer"
	case Symbol:
		return "Symbol"
	case Cons:
		return "Cons"
	case Function:
		return "Function"
	case Nil:
		return "Nil"
	case True:
		return "True"
	case String:
		return "String"
	case Lambda:
		return "Lambda"
	default:
		return fmt.Sprintf("Type(%v)", int(t))
	}
}

type Value struct {
	type_ Type
	value any
}

type ConsCell struct {
	Car *Value
	Cdr *Value
}

type FunctionValue = func(*Value) (*Value, error)

type LexicalScope = []map[string]*Value

type LambdaValue struct {
	Parameters *Value
	Program    []*Value
	Captured   LexicalScope
}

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

func NewTrue() *Value {
	return &Value{type_: True}
}

func NewString(value string) *Value {
	return &Value{type_: String, value: value}
}

func NewLambda(params *Value, program []*Value, current LexicalScope) *Value {
	return &Value{type_: Lambda, value: LambdaValue{
		Parameters: params,
		Program:    program,
		Captured:   current,
	}}
}

func (v *Value) Type() Type {
	return v.type_
}

func (v *Value) Value() any {
	return v.value
}

func (v *Value) ColoredString() string {
	switch v.type_ {
	case Integer:
		return fmt.Sprintf("\x1b[32m%v\x1b[m", strconv.FormatInt(v.value.(int64), 10))

	case Symbol:
		return fmt.Sprintf("\x1b[36m%v\x1b[m", v.value.(string))

	case Function:
		return "\x1b[35m<function>\x1b[m"

	case Nil:
		return "\x1b[34m<nil>\x1b[m"

	case True:
		return "\x1b[34m<true>\x1b[m"

	case Cons:
		head := v.AsCons()
		buf := "(" + head.Car.ColoredString()

		for {
			if head.Cdr.IsNil() {
				return buf + ")"
			}
			cons, ok := head.Cdr.IsCons()
			if !ok {
				return buf + " . " + head.Cdr.ColoredString() + ")"
			}
			buf += " " + cons.Car.ColoredString()
			head = cons
		}

	case String:
		return fmt.Sprintf("\x1b[33m%#v\x1b[m", v.value.(string))

	case Lambda:
		return "\x1b[35m<lambda>\x1b[m"
	}

	panic(fmt.Sprintf("invalid _Type value %v", v.type_))
}

var colorPattern = regexp.MustCompile(`\x1b\[[0-9]*m`)

func (v *Value) String() string {
	return colorPattern.ReplaceAllString(v.ColoredString(), "")
}

func prettyPrint(v *Value, indent int) string {
	if s := v.String(); indent*2+len([]rune(s)) < 80 {
		return s
	}

	switch v.type_ {
	case Cons:
		cons := v.AsCons()
		buf := fmt.Sprintf(
			"(%v",
			prettyPrint(cons.Car, indent+1),
		)

		v = cons.Cdr
		for v.type_ == Cons {
			cons := v.AsCons()

			buf += fmt.Sprintf(
				"\n%s%v",
				strings.Repeat(" ", indent+1),
				prettyPrint(cons.Car, indent+1),
			)
			v = cons.Cdr
		}

		if v.type_ != Nil {
			buf += fmt.Sprintf(
				"\n%s. %v",
				strings.Repeat(" ", indent+1),
				prettyPrint(v, indent+1),
			)
		}

		buf += ")"
		return buf

	default:
		return v.String()
	}
}

func (v *Value) PrettyPrint() string {
	return prettyPrint(v, 0)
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
		l := lhs.AsCons()
		r := rhs.AsCons()
		return l.Car.Equals(r.Car) && l.Cdr.Equals(r.Cdr)
	}

	if lhs.type_ == Lambda {
		// ひとまずFunctionと同じ挙動にしておく
		return false
	}

	return lhs.value == rhs.value
}

func (v *Value) IsInteger() (int64, bool) {
	if v.type_ != Integer {
		return 0, false
	}

	return v.value.(int64), true
}

func (v *Value) IsSymbol() (string, bool) {
	if v.type_ != Symbol {
		return "", false
	}

	return v.value.(string), true
}

func (v *Value) IsCons() (ConsCell, bool) {
	if v.type_ != Cons {
		return ConsCell{}, false
	}

	return v.value.(ConsCell), true
}

func (v *Value) IsFunction() (FunctionValue, bool) {
	if v.type_ != Function {
		return nil, false
	}

	return v.value.(FunctionValue), true
}

func (v *Value) IsNil() bool {
	return v.type_ == Nil
}

func (v *Value) IsTrue() bool {
	return v.type_ == True
}

func (v *Value) IsString() (string, bool) {
	if v.type_ != String {
		return "", false
	}

	return v.value.(string), true
}

func (v *Value) IsLambda() (LambdaValue, bool) {
	if v.type_ != Lambda {
		return LambdaValue{}, false
	}

	return v.value.(LambdaValue), true
}

func (v *Value) AsInteger() int64 {
	value, ok := v.IsInteger()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, Integer))
	}

	return value
}

func (v *Value) AsSymbol() string {
	value, ok := v.IsSymbol()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, Symbol))
	}

	return value
}

func (v *Value) AsCons() ConsCell {
	value, ok := v.IsCons()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, Cons))
	}

	return value
}

func (v *Value) AsFunction() FunctionValue {
	value, ok := v.IsFunction()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, Function))
	}

	return value
}

func (v *Value) AsString() string {
	value, ok := v.IsString()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, String))
	}

	return value
}

func (v *Value) AsLambda() LambdaValue {
	value, ok := v.IsLambda()
	if !ok {
		panic(fmt.Sprintf("%v (Type %v) is not Type %v", v, v.type_, Lambda))
	}

	return value
}
