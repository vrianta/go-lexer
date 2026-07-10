package golexer

import (
	"fmt"
	"strings"
)

type TokenType uint8

const (
	TokenEOF TokenType = iota

	TokenIdentifier
	TokenOperator
	TokenAccessor // define items which will be used to call child objects
	TokenLiteral

	TokenIndent
	TokenDedent

	TokenSpace
	TokenTab

	TokenLineEnd

	TokenUnknown
)

var tokenTypeString = [...]string{
	TokenEOF:        "EOF",
	TokenIdentifier: "Identifier",
	TokenOperator:   "Operator",
	TokenAccessor:   "Accessor",
	TokenLiteral:    "Literal",
	TokenIndent:     "Indent",
	TokenDedent:     "Dedent",
	TokenSpace:      "Space",
	TokenTab:        "Tab",
	TokenLineEnd:    "Line End",
	TokenUnknown:    "Unknown",
}

type token struct {
	Type  TokenType
	Value []byte

	Offset uint64
	Line   uint64
	Column uint64
}

type Tokens []token

func (t token) String() string {
	return fmt.Sprintf(
		"Token{Type:%s, Value:%q, Offset:%d, Line:%d, Column:%d}",
		tokenTypeString[t.Type],
		t.Value,
		t.Offset,
		t.Line,
		t.Column,
	)
}

func (t Tokens) Print() {
	for _, token := range t {
		fmt.Println(token)
	}
}

func (t Tokens) String() string {
	res := []string{}

	for _, token := range t {
		res = append(res, token.String())
	}

	return strings.Join(res, "\n")
}
