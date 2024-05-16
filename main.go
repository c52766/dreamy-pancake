package main

import (
	"fmt"
	"io"
	"os"

	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	prog, err := parser.Program(tokenizer.New(string(input)))
	if err != nil {
		panic(err)
	}

	for _, expr := range prog {
		fmt.Println(expr)
	}
}
