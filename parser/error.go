package parser

import (
	"fmt"

	"github.com/c52766/dreamy-pancake/token"
)

type ParseError struct {
	wanted []token.TokenKind
	got    token.Token
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("expected %v, but got %v (%+v)", e.wanted, e.got.Kind().String(), e.got)
}

func (e *ParseError) Append(kind ...token.TokenKind) *ParseError {
	return &ParseError{wanted: append(e.wanted, kind...), got: e.got}
}

func newError(got token.Token, wanted ...token.TokenKind) *ParseError {
	return &ParseError{wanted: wanted, got: got}
}
