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
		variables: []map[string]*v.Value{{}},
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
		cond, err := c.Eval(arguments[0])
		if err != nil {
			return nil, err
		}
		if valueutil.IsTruthy(cond) {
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
		name, ok := arguments[0].IsSymbol()
		if !ok {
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
		return v.NewLambda(arguments[0], arguments[1:]), nil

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
	if symbol, ok := calleeName.IsSymbol(); ok {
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
		f, _ := function.IsFunction()
		return f(arguments)

	case v.Lambda:
		c.variables = append(c.variables, map[string]*v.Value{})
		l, _ := function.IsLambda()
		parameters, vla := valueutil.IntoSlice(l.Parameters)
		if len(arguments) < len(parameters) {
			return nil, fmt.Errorf("calling %v: too few arguments (at least %v required)", calleeName, len(parameters))
		}
		for i, param := range parameters {
			name, ok := param.IsSymbol()
			if !ok {
				return nil, fmt.Errorf("calling %v: %v should be a symbol", calleeName, param)
			}
			c.variables[len(c.variables)-1][name] = arguments[i]
		}
		if vlaName, ok := vla.IsSymbol(); ok {
			c.variables[len(c.variables)-1][vlaName] = valueutil.FromSlice(arguments[len(parameters):])
		}

		var result *v.Value
		for _, p := range l.Program {
			var err error
			result, err = c.Eval(p)
			if err != nil {
				c.variables = c.variables[:len(c.variables)-1]
				return nil, err
			}
		}
		if result == nil {
			c.variables = c.variables[:len(c.variables)-1]
			return nil, fmt.Errorf("invalid lambda %v", calleeName)
		}
		c.variables = c.variables[:len(c.variables)-1]
		return result, nil

	default:
		return nil, fmt.Errorf("%v is not callable: %w", function, err)
	}
}

func (c *Computer) Eval(expression *v.Value) (*v.Value, error) {
	switch expression.Type() {
	case v.Integer, v.Function, v.Nil, v.String:
		return expression, nil

	case v.Symbol:
		symbol, _ := expression.IsSymbol()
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
