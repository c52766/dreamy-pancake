package token

import (
	"fmt"
	"strconv"
)

type TokenKind int

const (
	// エラー時に使用される、構造体のデフォルト値
	zero TokenKind = iota

	// Token.valueは使用しない
	LeftParen

	// Token.valueは使用しない
	RightParen

	// Token.valueは使用しない
	Quote

	// Token.valueは使用しない
	EOF

	// Token.valueの型は
	//	int64
	Integer

	// Token.valueの型は
	//	string
	Symbol

	// Token.valueの型は
	//	string
	String

	// Token.valueは使用しない
	Dot

	// Token.valueの型は
	//	KeywordKind
	Keyword

	// Token.valueは使用しない
	Quasiquote

	// Token.valueは使用しない
	Unquote
)

type KeywordKind int

const (
	InvalidKeyword KeywordKind = iota
	True
)

func (t TokenKind) String() string {
	switch t {
	case LeftParen:
		return "LeftParen"

	case RightParen:
		return "RightParen"

	case Quote:
		return "Quote"

	case EOF:
		return "EOF"

	case Integer:
		return "Integer"

	case Symbol:
		return "Symbol"

	case String:
		return "String"

	case Dot:
		return "Dot"

	case Keyword:
		return "Keyword"

	case Quasiquote:
		return "Quasiquote"

	case Unquote:
		return "Unquote"

	default:
		return strconv.Itoa(int(t))
	}
}

type Token struct {
	kind     TokenKind
	value    any
	position int
}

func (t Token) String() string {
	return fmt.Sprintf("%v(value %v) at byte %v", t.kind, t.value, t.position)
}

var Zero = Token{kind: zero}

func NewLeftParen(pos int) Token {
	return Token{kind: LeftParen, position: pos}
}

func NewRightParen(pos int) Token {
	return Token{kind: RightParen, position: pos}
}

func NewQuote(pos int) Token {
	return Token{kind: Quote, position: pos}
}

func NewEOF(pos int) Token {
	return Token{kind: EOF, position: pos}
}

func NewInteger(pos int, value int64) Token {
	return Token{kind: Integer, value: value, position: pos}
}

func NewSymbol(pos int, value string) Token {
	return Token{kind: Symbol, value: value, position: pos}
}

func NewString(pos int, value string) Token {
	return Token{kind: String, value: value, position: pos}
}

func NewDot(pos int) Token {
	return Token{kind: Dot, position: pos}
}

func NewKeyword(pos int, value KeywordKind) Token {
	return Token{kind: Keyword, position: pos, value: value}
}

func NewQuasiquote(pos int) Token {
	return Token{kind: Quasiquote, position: pos}
}

func NewUnquote(pos int) Token {
	return Token{kind: Unquote, position: pos}
}

func (t Token) Kind() TokenKind {
	return t.kind
}

func (t Token) Value() any {
	return t.value
}

func (t Token) Position() int {
	return t.position
}

func (t Token) ExpectInteger() (int64, bool) {
	if t.kind != Integer {
		return 0, false
	}

	return t.value.(int64), true
}

func (t Token) ExpectSymbol() (string, bool) {
	if t.kind != Symbol {
		return "", false
	}

	return t.value.(string), true
}

func (t Token) ExpectString() (string, bool) {
	if t.kind != String {
		return "", false
	}

	return t.value.(string), true
}

func (t Token) ExpectKeyword() (KeywordKind, bool) {
	if t.kind != Keyword {
		return InvalidKeyword, false
	}

	return t.value.(KeywordKind), true
}

func (t Token) Is(kind TokenKind) bool {
	return t.kind == kind
}
