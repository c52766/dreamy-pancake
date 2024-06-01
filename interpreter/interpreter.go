package interpreter

import (
	"errors"
	"fmt"
	"maps"
	"os"

	"github.com/c52766/dreamy-pancake/interpreter/builtin"
	v "github.com/c52766/dreamy-pancake/value"
	"github.com/c52766/dreamy-pancake/valueutil"
)

type Computer struct {
	lexical  [][]map[string]*v.Value
	resolver Resolver
}

func New() *Computer {
	return &Computer{
		lexical:  [][]map[string]*v.Value{{maps.Clone(builtin.Functions)}},
		resolver: func(_ string) ([]*v.Value, error) { return nil, errors.New("resolver not provided") },
	}
}

func (c *Computer) SetResolver(r Resolver) {
	c.resolver = r
}

// Deprecated: no longer needed
func (c *Computer) ImportBuiltin() {
}

func (c *Computer) AddGlobal(name string, value *v.Value) {
	c.lexical[0][0][name] = value
}

var errUndefinedKeyword = errors.New("errUndefinedKeyword")

const (
	justNArg   = "too few or many arguments (%v argument(s) required)"
	nOrMoreArg = "too few arguments (%v or more argument(s) required)"
	nToMArg    = "too few arguments (%v to %v argument(s) required)"
)

func (c *Computer) lexicalLastLast() map[string]*v.Value {
	return c.lexical[len(c.lexical)-1][len(c.lexical[len(c.lexical)-1])-1]
}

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
		fmt.Fprintf(
			os.Stderr,
			"%v: setq is deprecated and will be removed in future releases. Use define.\n",
			v.NewCons(
				v.NewSymbol(name),
				valueutil.FromSlice(arguments),
			),
		)
		fallthrough
	case "define":
		if len(arguments) != 2 {
			return nil, fmt.Errorf(justNArg, 2)
		}
		pattern := arguments[0]
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		m, err := valueutil.Match(pattern, value)
		if err != nil {
			return nil, err
		}
		for k, v := range m {
			c.lexicalLastLast()[k] = v
		}
		return value, nil

	// 字句スコープから変数を見つけ出し、その変数に値を代入する
	case "setl":
		fmt.Fprintf(
			os.Stderr,
			"%v: setl is deprecated and will be removed in future releases. Use update.\n",
			v.NewCons(
				v.NewSymbol(name),
				valueutil.FromSlice(arguments),
			),
		)
		fallthrough
	case "update":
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
		for i := len(current) - 1; 0 <= i; i-- {
			_, ok := current[i][name]
			if ok {
				current[i][name] = value
				return value, nil
			}
		}
		return nil, fmt.Errorf("undefined lexical variable %v", name)

	case "lambda":
		if len(arguments) < 2 {
			return nil, fmt.Errorf("missing parameters or function body")
		}
		// 新しいlambdaに現在の字句スコープを持たせる。この値は呼び出しの際に使用される。
		lexical := c.lexical[len(c.lexical)-1]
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
			_, err := c.Eval(p)
			if err != nil {
				return nil, fmt.Errorf(`package "%s": %w`, pkgName, err)
			}
		}
		return v.NewNil(), nil

	case "eval":
		if len(arguments) != 1 {
			return nil, fmt.Errorf(justNArg, 1)
		}
		value, err := c.Eval(arguments[0])
		if err != nil {
			return nil, err
		}
		return c.Eval(value)

	case "match":
		if len(arguments) != 2 {
			return nil, fmt.Errorf(justNArg, 2)
		}
		pattern := arguments[0]
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		matched, err := valueutil.Match(pattern, value)
		if err == nil {
			for k, v := range matched {
				c.lexicalLastLast()[k] = v
			}
			return v.NewTrue(), nil
		} else {
			return v.NewNil(), nil
		}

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

		// スタックに領域を設ける
		c.lexical = append(c.lexical, append(
			l.Captured,
			map[string]*v.Value{}, // setqと引数用の領域
		))
		defer func() {
			// 上で追加したスライスをc.lexicalから削除する
			c.lexical = c.lexical[:len(c.lexical)-1]
		}()

		// 仮引数と同じ名前の変数に実引数を代入する
		parameters, vla := valueutil.IntoSlice(l.Parameters)
		if len(arguments) < len(parameters) {
			if _, ok := vla.IsSymbol(); ok {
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
			c.lexicalLastLast()[name] = arguments[i]
		}
		if vlaName, ok := vla.IsSymbol(); ok {
			c.lexicalLastLast()[vlaName] =
				valueutil.FromSlice(arguments[len(parameters):])
		}

		// コードを実行する
		var result *v.Value
		for _, p := range l.Program {
			var err error
			result, err = c.Eval(p)
			if err != nil {
				return nil, fmt.Errorf("%v: %w", calleeName, err)
			}
		}
		if result == nil {
			panic(fmt.Sprintf("%v: len(LambdaValue.Program) == 0", calleeName))
		}

		return result, nil

	default:
		return nil, fmt.Errorf("%v (type %v) is not callable", function, function.Type().String())
	}
}

func (c *Computer) Eval(expression *v.Value) (*v.Value, error) {
	switch expression.Type() {
	case v.Integer, v.Function, v.Nil, v.String, v.True, v.Lambda:
		return expression, nil

	case v.Symbol:
		symbol, _ := expression.IsSymbol()

		scope := c.lexical[len(c.lexical)-1]
		for i := len(scope); 0 < i; i-- {
			result, ok := scope[i-1][symbol]
			if ok {
				return result, nil
			}
		}

		return nil, fmt.Errorf("undefined variable %v", symbol)

	case v.Cons:
		return c.evalList(expression)
	}

	return nil, fmt.Errorf("failed to evaluate %v", expression)
}
