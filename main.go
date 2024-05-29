package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/c52766/dreamy-pancake/interpreter"
	"github.com/c52766/dreamy-pancake/parser"
	"github.com/c52766/dreamy-pancake/repl"
	"github.com/c52766/dreamy-pancake/token"
	"github.com/c52766/dreamy-pancake/tokenizer"
)

var (
	fTokenizer = flag.Bool("tokenizer", false, "")
	fParser    = flag.Bool("parser", false, "")
	fRepl      = flag.Bool("repl", false, "")
	fVersion   = flag.Bool("version", false, "")
)

func main() {
	flag.Parse()

	if *fVersion {
		revision := "N/A"
		modified := ""
		info, ok := debug.ReadBuildInfo()
		if ok {
			for _, v := range info.Settings {
				if v.Key == "vcs.revision" {
					revision = v.Value
				} else if v.Key == "vcs.modified" && v.Value == "true" {
					modified = " (modified)"
				}
			}
		}
		if 7 < len(revision) {
			revision = revision[:7]
		}
		fmt.Printf("dreamy-pancake commit %v%v\n", revision, modified)
		return
	}

	c := interpreter.New()
	c.ImportBuiltin()
	dppath := os.Getenv("DPPATH")
	if dppath == "" {
		dppath = "."
	}
	c.SetResolver(interpreter.SimpleResolver(dppath))

	if *fRepl {
		repl.Run(c, os.Stdin, os.Stdout)
		return
	}

	stream := os.Stdin
	if filepath := flag.Arg(0); filepath != "" {
		var err error
		stream, err = os.Open(filepath)
		if err != nil {
			panic(err)
		}
	}

	input, err := io.ReadAll(stream)
	if err != nil {
		panic(err)
	}

	if *fTokenizer {
		t := tokenizer.New(string(input))
		for {
			t, err := t.Consume()
			if err != nil {
				panic(err)
			}
			fmt.Printf("T> %14v %+v\n", t.Kind().String(), t)
			if t.Is(token.EOF) {
				break
			}
		}
	}

	prog, err := parser.Program(tokenizer.New(string(input)))
	if err != nil {
		panic(err)
	}

	if *fParser {
		for _, p := range prog {
			fmt.Printf("P> %v\n", p)
		}
	}

	for _, p := range prog {
		if _, err := c.Eval(p); err != nil {
			panic(err)
		}
	}
}
