package interpreter

import (
	"errors"
	"fmt"

	"github.com/c52766/dreamy-pancake/interpreter/builtin"
	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

type Computer struct {
	dynamic  []map[string]*v.Value
	lexical  [][]map[string]*v.Value
	resolver Resolver
}

func New() *Computer {
	return &Computer{
		dynamic:  []map[string]*v.Value{{}},
		lexical:  [][]map[string]*v.Value{},
		resolver: func(_ string) ([]*v.Value, error) { return nil, errors.New("resolver not provided") },
	}
}

func (c *Computer) SetResolver(r Resolver) {
	c.resolver = r
}

func (c *Computer) ImportBuiltin() {
	for k, v := range builtin.Functions {
		c.dynamic[0][k] = v
	}
}

func (c *Computer) AddGlobal(name string, value *v.Value) {
	c.dynamic[0][name] = value
}

var errUndefinedKeyword = errors.New("errUndefinedKeyword")

const (
	justNArg   = "too few or many arguments (%v argument(s) required)"
	nOrMoreArg = "too few arguments (%v or more argument(s) required)"
	nToMArg    = "too few arguments (%v to %v argument(s) required)"
)

func (c *Computer) evalSpecialForm(name string, arguments []*v.Value) (*v.Value, error) {
	switch name {
	case "if":
		if len(arguments) < 2 || 3 < len(arguments) {
			return nil, fmt.Errorf(nToMArg, 2, 3)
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
			return nil, fmt.Errorf(justNArg, 1)
		}
		return arguments[0], nil

	case "setq":
		if len(arguments) != 2 {
			return nil, fmt.Errorf(justNArg, 2)
		}
		name, ok := arguments[0].IsSymbol()
		if !ok {
			return nil, fmt.Errorf("%v is not Symbol", arguments[0])
		}
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		c.dynamic[len(c.dynamic)-1][name] = value
		return value, nil

	// 字句スコープから変数を見つけ出し、その変数に値を代入する
	case "setl":
		if len(arguments) != 2 {
			return nil, fmt.Errorf(justNArg, 2)
		}
		name, ok := arguments[0].IsSymbol()
		if !ok {
			return nil, fmt.Errorf("%v is not Symbol", arguments[0])
		}
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		current := c.lexical[len(c.lexical)-1]
		for i := len(current) - 1; 0 <= len(current); i-- {
			_, ok := current[i][name]
			if ok {
				current[i][name] = value
				return value, nil
			}
		}
		return nil, fmt.Errorf("undefined lexical variable %v", name)

	// 字句スコープから変数を見つけ出し、その値を返す
	case "getl":
		if len(arguments) != 1 {
			return nil, fmt.Errorf(justNArg, 1)
		}
		name, ok := arguments[0].IsSymbol()
		if !ok {
			return nil, fmt.Errorf("%v is not Symbol", arguments[0])
		}
		current := c.lexical[len(c.lexical)-1]
		for i := len(current) - 1; 0 <= len(current); i-- {
			value, ok := current[i][name]
			if ok {
				return value, nil
			}
		}
		return nil, fmt.Errorf("undefined lexical variable %v", name)

	case "lambda":
		if len(arguments) < 2 {
			return nil, fmt.Errorf("missing parameters or function body")
		}
		lexical := []map[string]*v.Value{}
		// このlambda作成が外側のlambda内で行われている場合、
		// 外側のlambdaの字句スコープを作成するlambdaに含める
		if 0 < len(c.lexical) {
			lexical = c.lexical[len(c.lexical)-1]
		}
		// 現在のスタックを字句スコープに追加する
		lexical = append(lexical, c.dynamic[len(c.dynamic)-1])
		return v.NewLambda(
			arguments[0],
			arguments[1:],
			lexical,
		), nil

	case "require":
		if len(arguments) != 1 {
			return nil, fmt.Errorf(justNArg, 1)
		}
		pkgName, ok := arguments[0].IsString()
		if !ok {
			return nil, fmt.Errorf("%v is not String", arguments[0])
		}
		program, err := c.resolver(pkgName)
		if err != nil {
			return nil, err
		}
		for _, p := range program {
			c.Eval(p)
		}
		return v.NewNil(), nil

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
		return nil, fmt.Errorf("cannot evaluate non-nil-terminated list %v", list)
	}

	// 先頭の要素は関数とみなされる
	// まず特殊形式か確認し、違うなら評価後の値を関数とみなし実行する
	calleeName, _ := valueutil.Car(list)
	if symbol, ok := calleeName.IsSymbol(); ok {
		result, err := c.evalSpecialForm(symbol, arguments)
		if err == nil {
			return result, nil
		} else if err != errUndefinedKeyword {
			return result, fmt.Errorf("special form %v: %w", symbol, err)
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
		result, err := f(arguments)
		if err != nil {
			return nil, fmt.Errorf("%v: %w", calleeName, err)
		}
		return result, nil

	case v.Lambda:
		l, _ := function.IsLambda()
		c.dynamic = append(c.dynamic, map[string]*v.Value{})
		c.lexical = append(c.lexical, l.Captured)
		parameters, vla := valueutil.IntoSlice(l.Parameters)
		if len(arguments) < len(parameters) {
			if vla.IsSymbol_() {
				return nil, fmt.Errorf("%v: "+nOrMoreArg, calleeName, len(parameters))
			} else {
				return nil, fmt.Errorf("%v: "+justNArg, calleeName, len(parameters))
			}
		}
		for i, param := range parameters {
			name, ok := param.IsSymbol()
			if !ok {
				return nil, fmt.Errorf("%v: %v should be a symbol", calleeName, param)
			}
			c.dynamic[len(c.dynamic)-1][name] = arguments[i]
		}
		if vlaName, ok := vla.IsSymbol(); ok {
			c.dynamic[len(c.dynamic)-1][vlaName] = valueutil.FromSlice(arguments[len(parameters):])
		}

		var result *v.Value
		for _, p := range l.Program {
			var err error
			result, err = c.Eval(p)
			if err != nil {
				c.dynamic = c.dynamic[:len(c.dynamic)-1]
				c.lexical = c.lexical[:len(c.lexical)-1]
				return nil, fmt.Errorf("%v: %w", calleeName, err)
			}
		}
		if result == nil {
			panic(fmt.Sprintf("%v: len(LambdaValue.Program) == 0", calleeName))
		}
		c.dynamic = c.dynamic[:len(c.dynamic)-1]
		c.lexical = c.lexical[:len(c.lexical)-1]
		return result, nil

	default:
		return nil, fmt.Errorf("%v (type %v) is not callable", function, function.Type().String())
	}
}

func (c *Computer) Eval(expression *v.Value) (*v.Value, error) {
	switch expression.Type() {
	case v.Integer, v.Function, v.Nil, v.String:
		return expression, nil

	case v.Symbol:
		symbol, _ := expression.IsSymbol()
		// current scope
		result, ok := c.dynamic[len(c.dynamic)-1][symbol]
		if ok {
			return result, nil
		}
		// lexical scope
		if 0 < len(c.lexical) {
			for _, m := range c.lexical[len(c.lexical)-1] {
				result, ok := m[symbol]
				if ok {
					return result, nil
				}
			}
		}
		// global
		result, ok = c.dynamic[0][symbol]
		if ok {
			return result, nil
		}
		return nil, fmt.Errorf("undefined variable %v", symbol)

	case v.Cons:
		return c.evalList(expression)
	}

	return nil, fmt.Errorf("failed to evaluate %v", expression)
}
