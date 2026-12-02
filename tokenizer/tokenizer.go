package tokenizer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/c52766/dreamy-pancake/token"
)

type Tokenizer struct {
	input       string
	originalLen int
	isPeeked    bool
	peeked      token.Token
	peekedError error
}

func New(input string) *Tokenizer {
	return &Tokenizer{
		input:       input,
		originalLen: len(input),
		isPeeked:    false,
		peeked:      token.Zero,
	}
}

var (
	rInteger = regexp.MustCompile(`^[0-9]+`)
	rSymbol  = regexp.MustCompile(`^[a-zA-Z_@%&*+/<=>^|-][a-zA-Z0-9_@%&*+/<=>^|-]*`)
	rKeyword = regexp.MustCompile(`^#(t)`)
)

// ファイル先頭から数えたバイト数
func (t *Tokenizer) current() int {
	return t.originalLen - len(t.input)
}

func (t *Tokenizer) skipSpaces() {
	for {
		if len(t.input) == 0 {
			return
		}

		switch t.input[0] {
		case ' ', '\t', '\r', '\n':
			t.input = t.input[1:]

		case ';':
			end := strings.IndexByte(t.input, '\n')
			if end == -1 {
				end = len(t.input)
			}
			t.input = t.input[end:]

		default:
			return
		}
	}
}

// isPeekedと関連するフィールドを無視し、inputを読み進めて次のトークンを返す
func (t *Tokenizer) forceNext() (token.Token, error) {
	t.skipSpaces()

	if t.input == "" {
		return token.NewEOF(t.current()), nil
	}

	switch t.input[0] {
	case '(':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewLeftParen(pos), nil

	case ')':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewRightParen(pos), nil

	case '\'':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewQuote(pos), nil

	case '.':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewDot(pos), nil

	case '`':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewQuasiquote(pos), nil

	case ',':
		pos := t.current()
		t.input = t.input[1:]
		return token.NewUnquote(pos), nil
	}

	if s := rInteger.FindString(t.input); s != "" {
		value, err := strconv.ParseInt(s, 10, 64)

		if err != nil {
			// 念のためpanicを書いたが、おそらくこれが実行されることはない
			panic(fmt.Sprintf("tokenizer failed to parse integer: %v", err))
		}

		pos := t.current()
		t.input = t.input[len(s):]
		return token.NewInteger(pos, value), nil
	}

	if s := rSymbol.FindString(t.input); s != "" {
		pos := t.current()
		t.input = t.input[len(s):]
		return token.NewSymbol(pos, s), nil
	}

	if m := rKeyword.FindStringSubmatch(t.input); m != nil {
		pos := t.current()

		switch m[1] {
		case "t":
			t.input = t.input[len(m[0]):]
			return token.NewKeyword(pos, token.True), nil

		default:
			// should be unreachable
			panic(fmt.Errorf("invalid keyword %v", m[0]))
		}
	}

	if t.input[0] == '"' {
		pos := t.current()
		value := []byte{}
		i := 1
	outer:
		for {
			if len(t.input) == i {
				return token.Zero, fmt.Errorf("invalid string literal at byte %v", pos)
			}

			switch t.input[i] {
			case '\\':
				value = append(value, t.input[i+1])
				i += 2
			case '"':
				i += 1
				break outer
			default:
				value = append(value, t.input[i])
				i += 1
			}
		}
		t.input = t.input[i:]
		return token.NewString(pos, string(value)), nil
	}

	return token.Zero, fmt.Errorf("failed to tokenize: '%v'", t.input)
}

// 次のトークンを返す。
// 直前に.Peekが呼ばれている場合、その結果を返す。
func (t *Tokenizer) Consume() (token.Token, error) {
	if t.isPeeked {
		t.isPeeked = false
		return t.peeked, t.peekedError
	}

	t.peeked, t.peekedError = t.forceNext()
	return t.peeked, t.peekedError
}

// 次のトークンを先読みして返す。
func (t *Tokenizer) Peek() (token.Token, error) {
	if t.isPeeked {
		return t.peeked, t.peekedError
	}

	t.peeked, t.peekedError = t.forceNext()
	t.isPeeked = true
	return t.peeked, t.peekedError
}
