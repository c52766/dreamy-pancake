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

		pattern := arguments[0]
		value, err := c.Eval(arguments[1])
		if err != nil {
			return nil, err
		}
		matched, err := valueutil.Match(pattern, value)
		if err != nil {
			return nil, err
		}

		current := c.lexical[len(c.lexical)-1]
	outer:
		for name, value := range matched {
			// 字句スコープから変数を探す
			for i := len(current) - 1; 0 <= i; i-- {
				_, ok := current[i][name]

				if ok {
					// 見つかった
					current[i][name] = value
					continue outer
				}
			}
			// 見つからなかった
			return nil, fmt.Errorf("undefined variable %v", name)
		}
		return value, nil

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

	case "eval", "unquote":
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

	case "variables":
		if len(arguments) != 0 {
			return nil, fmt.Errorf(justNArg, 0)
		}
		variables := []*v.Value{}
		for name, value := range c.lexicalLastLast() {
			variables = append(
				variables,
				v.NewCons(v.NewSymbol(name), value),
			)
		}
		return valueutil.FromSlice(variables), nil

	case "quasiquote":
		if len(arguments) != 1 {
			return nil, fmt.Errorf(justNArg, 1)
		}
		return c.evalQuasiquote(arguments[0])

	default:
		return nil, errUndefinedKeyword
	}
}

// 引数はvalue.Consでなければならない
func (c *Computer) evalCall(list *v.Value) (*v.Value, error) {
	cons := list.AsCons()
	callee := cons.Car
	rawArguments := cons.Cdr

	// 特殊形式の判定
	if name, ok := callee.IsSymbol(); ok {
		args, _ := valueutil.IntoSlice(rawArguments)
		result, err := c.evalSpecialForm(name, args)
		if err == nil {
			return result, nil
		} else if err != errUndefinedKeyword {
			return nil, fmt.Errorf("%v: %w", name, err)
		}
	}

	// 引数を評価する
	arguments, err := c.evalArguments(rawArguments)
	if err != nil {
		return nil, err
	}

	function, err := c.Eval(callee)
	if err != nil {
		return nil, err
	}

	switch function.Type() {
	case v.Function:
		fn := function.AsFunction()

		result, err := fn(arguments)

		if err != nil {
			return nil, fmt.Errorf("%v: %w", callee, err)
		}
		return result, nil

	case v.Lambda:
		l := function.AsLambda()

		// スタックに領域を設ける
		c.lexical = append(c.lexical, append(
			l.Captured,
			map[string]*v.Value{}, // setqと引数用の領域
		))
		defer func() {
			// 上で追加したスライスをc.lexicalから削除する
			c.lexical = c.lexical[:len(c.lexical)-1]
		}()

		// 仮引数に実引数を代入する
		matched, err := valueutil.Match(l.Parameters, arguments)
		if err != nil {
			return nil, fmt.Errorf("%v: %w", callee, err)
		}
		for pName, aValue := range matched {
			c.lexicalLastLast()[pName] = aValue
		}

		// コードを実行する
		var result *v.Value
		for _, p := range l.Program {
			var err error
			result, err = c.Eval(p)
			if err != nil {
				return nil, fmt.Errorf("%v: %w", callee, err)
			}
		}
		if result == nil {
			panic(fmt.Sprintf("%v: len(LambdaValue.Program) == 0", callee))
		}

		return result, nil

	default:
		return nil, fmt.Errorf("%v (type %v) is not callable", function, function.Type().String())
	}
}

func (c *Computer) evalArguments(list *v.Value) (*v.Value, error) {
	switch list.Type() {
	case v.Cons:
		cons := list.AsCons()

		car, err := c.Eval(cons.Car)
		if err != nil {
			return nil, err
		}

		cdr, err := c.evalArguments(cons.Cdr)
		if err != nil {
			return nil, err
		}

		return v.NewCons(car, cdr), nil

	default:
		cdr, err := c.Eval(list)
		if err != nil {
			return nil, err
		}
		if cdr.Type() == v.Cons {
			return c.evalArguments(cdr)
		}
		return cdr, nil
	}
}

func (c *Computer) evalQuasiquote(argument *v.Value) (*v.Value, error) {
	switch argument.Type() {
	case v.Cons:
		cons := argument.AsCons()
		if sym, ok := cons.Car.IsSymbol(); ok && sym == "unquote" {
			return c.Eval(argument)
		} else {
			elements := []*v.Value{}

			head := argument
			for head.Type() == v.Cons {
				cons := head.AsCons()

				evaluated, err := c.evalQuasiquote(cons.Car)
				if err != nil {
					return nil, err
				}
				elements = append(elements, evaluated)

				head = cons.Cdr
			}

			return valueutil.FromSliceWithTerminal(elements, head), nil
		}

	default:
		return argument, nil
	}
}

func (c *Computer) Eval(expression *v.Value) (*v.Value, error) {
	switch expression.Type() {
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
		return c.evalCall(expression)

	default:
		return expression, nil
	}
}
