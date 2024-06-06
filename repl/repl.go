package repl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/c52766/dreamy-pancake/interpreter"
	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/tokenizer"
)

func leftMoreThanRight(s string) bool {
	l := 0
	r := 0
	for _, c := range s {
		if c == '(' {
			l += 1
		} else if c == ')' {
			r += 1
		}
	}
	return l > r
}

func Run(c *interpreter.Computer, in io.Reader, out io.Writer) {
	signal.Ignore(os.Interrupt)

	sc := bufio.NewScanner(in)
	buf := ""
	for {
		if buf == "" {
			fmt.Fprint(out, "dreamy-pancake> ")
		} else {
			fmt.Fprint(out, "> ")
		}
		if !sc.Scan() {
			break
		}

		buf += sc.Text()
		if leftMoreThanRight(buf) {
			continue
		}

		prog, err := parser.Program(tokenizer.New(buf))
		if err != nil {
			fmt.Fprintln(out, "\x1b[31merror\x1b[m:", err)
		} else {
			for _, expr := range prog {
				value, err := c.Eval(expr)
				if err != nil {
					fmt.Fprintln(out, "\x1b[31merror\x1b[m:", err)
				} else {
					fmt.Fprintf(out, "=> %v\n", value.ColoredString())
				}
			}
		}

		buf = ""
	}
}
