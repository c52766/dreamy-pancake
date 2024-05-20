package interpreter

import (
	"os"
	"path/filepath"

	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
	v "github.com/c52766/dreamy-pancake/value"
)

type Resolver = func(string) ([]*v.Value, error)

func DefaultResolver(root string) Resolver {
	return func(path string) ([]*v.Value, error) {
		bytes, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return nil, err
		}

		prog, err := parser.Program(tokenizer.New(string(bytes)))
		if err != nil {
			return nil, err
		}

		return prog, nil
	}
}
