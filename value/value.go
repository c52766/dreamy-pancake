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

type FunctionValue = func([]*Value) (*Value, error)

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

	case True:
		return "<true>"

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

	case String:
		return strconv.Quote(v.value.(string))

	case Lambda:
		return "<lambda>"
	}

	panic(fmt.Sprintf("invalid _Type value %v", v.type_))
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectInteger() (int64, error) {
	if v.type_ != Integer {
		return 0, errors.New("not Integer")
	}

	return v.value.(int64), nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectSymbol() (string, error) {
	if v.type_ != Symbol {
		return "", errors.New("not Symbol")
	}

	return v.value.(string), nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectCons() (ConsCell, error) {
	if v.type_ != Cons {
		return ConsCell{}, errors.New("not Cons")
	}

	return v.value.(ConsCell), nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectFunction() (FunctionValue, error) {
	if v.type_ != Function {
		return nil, errors.New("not Function")
	}

	return v.value.(FunctionValue), nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectNil() error {
	if v.type_ != Nil {
		return errors.New("not Nil")
	}

	return nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectString() (string, error) {
	if v.type_ != String {
		return "", errors.New("not String")
	}

	return v.value.(string), nil
}

// Deprecated: use Is* and Is*_
func (v *Value) ExpectLambda() (LambdaValue, error) {
	if v.type_ != Lambda {
		return LambdaValue{}, errors.New("not Lambda")
	}

	return v.value.(LambdaValue), nil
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

func (v *Value) IsInteger_() bool {
	_, b := v.IsInteger()
	return b
}

func (v *Value) IsSymbol() (string, bool) {
	if v.type_ != Symbol {
		return "", false
	}

	return v.value.(string), true
}

func (v *Value) IsSymbol_() bool {
	_, b := v.IsSymbol()
	return b
}

func (v *Value) IsCons() (ConsCell, bool) {
	if v.type_ != Cons {
		return ConsCell{}, false
	}

	return v.value.(ConsCell), true
}

func (v *Value) IsCons_() bool {
	_, b := v.IsCons()
	return b
}

func (v *Value) IsFunction() (FunctionValue, bool) {
	if v.type_ != Function {
		return nil, false
	}

	return v.value.(FunctionValue), true
}

func (v *Value) IsFunction_() bool {
	_, b := v.IsFunction()
	return b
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

func (v *Value) IsString_() bool {
	_, b := v.IsString()
	return b
}

func (v *Value) IsLambda() (LambdaValue, bool) {
	if v.type_ != Lambda {
		return LambdaValue{}, false
	}

	return v.value.(LambdaValue), true
}

func (v *Value) IsLambda_() bool {
	_, b := v.IsLambda()
	return b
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
