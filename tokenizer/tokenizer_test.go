package tokenizer_test

import (
	"testing"

	"github.com/c52766/dreamy-pancake/token"
	"github.com/c52766/dreamy-pancake/tokenizer"
	"github.com/stretchr/testify/assert"
)

func TestTokenizerNextReturnsLeftParen(t *testing.T) {
	tr := tokenizer.New("(")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.LeftParen, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsRightParen(t *testing.T) {
	tr := tokenizer.New(")")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.RightParen, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsEOF(t *testing.T) {
	tr := tokenizer.New("")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.EOF, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsInteger(t *testing.T) {
	tr := tokenizer.New("42")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, 0, tn.Position())

	value, ok := tn.ExpectInteger()
	assert.Equal(t, int64(42), value)
	assert.Equal(t, true, ok)
}

func TestTokenizerNextReturnsSymbol(t *testing.T) {
	tr := tokenizer.New("foo")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, 0, tn.Position())

	value, ok := tn.ExpectSymbol()
	assert.Equal(t, "foo", value)
	assert.Equal(t, true, ok)
}

func TestTokenizerConsumeReturnsString(t *testing.T) {
	tr := tokenizer.New(`"string"`)

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.String, tn.Kind())
	assert.Equal(t, "string", tn.Value())
}

func TestTokenizerConsumeReturnsStringEscapedDoubleQuote(t *testing.T) {
	tr := tokenizer.New(`"str\"ing"`)

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.String, tn.Kind())
	assert.Equal(t, "str\"ing", tn.Value())
}

func TestTokenizerNextReturnsDot(t *testing.T) {
	tr := tokenizer.New(".")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.Dot, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsQuasiquote(t *testing.T) {
	tr := tokenizer.New("`")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.Quasiquote, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsUnquote(t *testing.T) {
	tr := tokenizer.New(",")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.Unquote, tn.Kind())
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextReturnsKeyword(t *testing.T) {
	tr := tokenizer.New("#t")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.Keyword, tn.Kind())
	assert.Equal(t, token.True, tn.Value().(token.KeywordKind))
	assert.Equal(t, 0, tn.Position())
}

func TestTokenizerNextSkipsSpaces(t *testing.T) {
	tr := tokenizer.New("    \t\t\t\t\t\n\n\n\n\n\n\n(")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.LeftParen, tn.Kind())
	assert.Equal(t, 16, tn.Position())
}

func TestTokenizerNextSkipsACarriageReturn(t *testing.T) {
	tr := tokenizer.New("\r(")

	tn, err := tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, token.LeftParen, tn.Kind())
	assert.Equal(t, 1, tn.Position())
}

func TestTokenizerNextReturnsMultipleTokens(t *testing.T) {
	tr := tokenizer.New("(add 1 2)")

	// LeftParen Symbol("add") Integer(1) Integer(2) RightParen expected

	tn, _ := tr.Consume()
	assert.Equal(t, true, tn.Is(token.LeftParen))

	tn, _ = tr.Consume()
	valS, _ := tn.ExpectSymbol()
	assert.Equal(t, "add", valS)

	tn, _ = tr.Consume()
	valI, _ := tn.ExpectInteger()
	assert.Equal(t, int64(1), valI)

	tn, _ = tr.Consume()
	valI, _ = tn.ExpectInteger()
	assert.Equal(t, int64(2), valI)

	tn, _ = tr.Consume()
	assert.Equal(t, true, tn.Is(token.RightParen))

	tn, _ = tr.Consume()
	assert.Equal(t, true, tn.Is(token.EOF))
}

func TestTokenizerPeek(t *testing.T) {
	tr := tokenizer.New("(")

	tn, err := tr.Peek()
	assert.Equal(t, nil, err)
	assert.Equal(t, true, tn.Is(token.LeftParen))

	tn, err = tr.Peek()
	assert.Equal(t, nil, err)
	assert.Equal(t, true, tn.Is(token.LeftParen))

	tn, err = tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, true, tn.Is(token.LeftParen))

	tn, err = tr.Consume()
	assert.Equal(t, nil, err)
	assert.Equal(t, true, tn.Is(token.EOF))
}
