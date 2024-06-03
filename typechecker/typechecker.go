package typechecker

import (
	"fmt"
	"strings"

	vp "github.com/c52766/dreamy-pancake/value"
)

type Pred func(*vp.Value) error

const (
	invalidType     = "%v expected"
	notEnoughLength = "too few arguments: %v or more expected"
	tooFew          = "too few arguments: %v expected"
	tooMany         = "too many arguments: %v expected"
)

var Any Pred = func(v *vp.Value) error {
	return nil
}

func Just(t vp.Type) Pred {
	return func(v *vp.Value) error {
		if v.Type() != t {
			return fmt.Errorf(invalidType, t)
		}

		return nil
	}
}

func Cons(car Pred, cdr Pred) Pred {
	return func(v *vp.Value) error {
		cons, ok := v.IsCons()
		if !ok {
			return fmt.Errorf(invalidType, vp.Cons)
		}

		if err := car(cons.Car); err != nil {
			return err
		}

		if err := cdr(cons.Cdr); err != nil {
			return err
		}

		return nil
	}
}

func All(t Pred) Pred {
	return AtLeast(0, t)
}

func NonNilAll(terminal, t Pred) Pred {
	return NonNilAtLeast(0, terminal, t)
}

func AtLeast(n int, t Pred) Pred {
	return NonNilAtLeast(n, Just(vp.Nil), t)
}

func NonNilAtLeast(n int, terminal, t Pred) Pred {
	return func(v *vp.Value) error {
		i := 0

		for v.Type() == vp.Cons {
			cons := v.AsCons()

			if err := t(cons.Car); err != nil {
				return err
			}

			i++
			v = cons.Cdr
		}

		if i < n {
			return fmt.Errorf(notEnoughLength, n)
		}

		return terminal(v)
	}
}

func List(ts ...Pred) Pred {
	pred := NonNilList(Just(vp.Nil), ts...)
	return func(v *vp.Value) error {
		err := pred(v)
		if err == nil {
			return nil
		} else if strings.HasSuffix(err.Error(), "Nil expected") {
			return fmt.Errorf(tooMany, len(ts))
		} else {
			return err
		}
	}
}

func NonNilList(terminal Pred, ps ...Pred) Pred {
	return func(v *vp.Value) error {
		for _, p := range ps {
			cons, ok := v.IsCons()
			if !ok {
				return fmt.Errorf(tooFew, len(ps))
			}

			if err := p(cons.Car); err != nil {
				return err
			}

			v = cons.Cdr
		}

		return terminal(v)
	}
}

func OneOf(predicates ...Pred) func(*vp.Value) (int, error) {
	return func(v *vp.Value) (int, error) {
		errors := []error{}
		for i, p := range predicates {
			err := p(v)
			if err == nil {
				return i, nil
			}
			errors = append(errors, err)
		}

		return 0, fmt.Errorf("%v should satisfy one of these conditions: %v", v, errors)
	}
}
