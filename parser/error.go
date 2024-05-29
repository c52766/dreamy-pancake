package parser

import (
	"fmt"

	"github.com/c52766/dreamy-pancake/token"
)

// 先頭の先読みで規則に一致しなかった場合に返却するエラー
type lookaheadError struct {
	expected []token.TokenKind
	actual   token.Token
}

func newLookaheadError(actual token.Token, expected ...token.TokenKind) error {
	return &lookaheadError{
		expected: expected,
		actual:   actual,
	}
}

func (l *lookaheadError) Error() string {
	return fmt.Sprintf(
		"expected %v, but got %v(%v) at byte %v",
		l.expected,
		l.actual.Kind(),
		l.actual.Value(),
		l.actual.Position(),
	)
}

type syntaxError struct {
	error
}

func newSyntaxError(err error) error {
	if _, ok := err.(*syntaxError); ok {
		return err
	}

	return &syntaxError{error: err}
}

func (s *syntaxError) Error() string {
	return fmt.Sprintf("syntax error: %v", s.error)
}
