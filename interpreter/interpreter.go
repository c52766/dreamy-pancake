package interpreter

import (
	"errors"
	"fmt"

	"github.com/c52766/dreamy-pancake/interpreter/builtin"
	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

type Computer struct {
	variables []map[string]*v.Value
}

func New() *Computer {
	return &Computer{
		variables: []map[string]*v.Value{map[string]*v.Value{}},
	}
}

func (c *Computer) ImportBuiltin() {
	for k, v := range builtin.Functions {
		c.variables[0][k] = v
	}
}

func (c *Computer) AddGlobal(name string, value *v.Value) {
	c.variables[0][name] = value
}

var errUndefinedKeyword = errors.New("errUndefinedKeyword")

func (c *Computer) evalSpecialForm(name string, arguments []*v.Value) (*v.Value, error) {
	switch name {
	case "if":
		if len(arguments) < 2 || 3 < len(arguments) {
			return nil, fmt.Errorf("if requires from 2 to 3 arguments")
		}
		if valueutil.IsTruthy(arguments[0]) {
			result, err := c.Eval(arguments[1])
			return result, err
		} else if len(arguments) == 3 {
			result, err := c.Eval(arguments[2])
			return result, err
		} else {
			return v.NewNil(), nil
		}

	case "quote":
		if len(arguments) != 1 {
			return nil, fmt.Errorf("if requires from 1 argument")
		}
		return arguments[0], nil

	case "setq":
		if len(arguments) != 2 {
			return nil, fmt.Errorf("setq requires name and value")
		}
		name, err := arguments[0].ExpectSymbol()
		if err != nil {
			return nil, fmt.Errorf("setq: first argument is not symbol: %v", arguments[0])
		}
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		c.variables[len(c.variables)-1][name] = value
		return value, nil

	case "lambda":
		if len(arguments) < 2 {
			return nil, fmt.Errorf("missing parameters or function body")
		}
		paramValues, err := valueutil.ToSlice(arguments[0])
		if err != nil {
			return nil, fmt.Errorf("parameter is not a list")
		}
		params := []string{}
		for _, p := range paramValues {
			val, err := p.ExpectSymbol()
			if err != nil {
				return nil, fmt.Errorf("parameter list should contain only symbols: %v is not a symbol", p)
			}
			params = append(params, val)
		}
		return v.NewLambda(params, arguments[1:]), nil

	default:
		return nil, errUndefinedKeyword
	}
}

// 第1引数はvalue.Listでなければならない
func (c *Computer) evalList(list *v.Value) (*v.Value, error) {
	// 引数部分をスライスに変換する(評価はまだしない)
	argumentsValue, _ := valueutil.Cdr(list)
	arguments, err := valueutil.ToSlice(argumentsValue)
	if err != nil {
		return nil, fmt.Errorf("invalid list %v", list)
	}

	// 先頭の要素は関数とみなされる
	// まず特殊形式か確認し、違うなら評価後の値を関数とみなし実行する
	calleeName, _ := valueutil.Car(list)
	if symbol, err := calleeName.ExpectSymbol(); err == nil {
		result, err := c.evalSpecialForm(symbol, arguments)
		if !errors.Is(err, errUndefinedKeyword) {
			return result, err
		}
	}

	// 予約語でないことが確認できたので引数を評価する
	for i := range arguments {
		arguments[i], err = c.Eval(arguments[i])
		if err != nil {
			return nil, err
		}
	}

	function, err := c.Eval(calleeName)
	if err != nil {
		return nil, err
	}

	switch function.Type() {
	case v.Function:
		f, _ := function.ExpectFunction()
		return f(arguments)

	case v.Lambda:
		c.variables = append(c.variables, map[string]*v.Value{})
		l, _ := function.ExpectLambda()
		if len(arguments) < len(l.Parameters) {
			return nil, fmt.Errorf("too few arguments to call %v (at least %v required)", calleeName, len(l.Parameters))
		}
		for i, p := range l.Parameters {
			c.variables[len(c.variables)-1][p] = arguments[i]
		}
		var last *v.Value
		for _, p := range l.Program {
			var err error
			last, err = c.Eval(p)
			if err != nil {
				c.variables = c.variables[:len(c.variables)-1]
				return nil, err
			}
		}
		if last == nil {
			return nil, fmt.Errorf("invalid lambda %v", calleeName)
		}
		return last, nil

	default:
		return nil, fmt.Errorf("%v is not a keyword or function: %w", function, err)
	}
}

func (c *Computer) Eval(expression *v.Value) (*v.Value, error) {
	switch expression.Type() {
	case v.Integer, v.Function, v.Nil, v.String:
		return expression, nil

	case v.Symbol:
		symbol, _ := expression.ExpectSymbol()
		// current scope
		result, ok := c.variables[len(c.variables)-1][symbol]
		if ok {
			return result, nil
		}
		// global
		result, ok = c.variables[0][symbol]
		if ok {
			return result, nil
		}
		return nil, fmt.Errorf("undefined variable %v", symbol)

	case v.Cons:
		return c.evalList(expression)
	}

	return nil, fmt.Errorf("failed to evaluate %v", expression)
}
