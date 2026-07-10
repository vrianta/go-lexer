package tests

import (
	"testing"

	"github.com/vrianta/golexer/v1"
)

func TestYAMLLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []golexer.TokenType
	}{
		{
			name:  "Simple Mapping",
			input: "name: Joy\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Integer",
			input: "port: 5432\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Float",
			input: "version: 1.0\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Boolean",
			input: "enabled: true\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenKeyword,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Sequence",
			input: `languages:
- Go
- Rust
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,

				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,

				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Flow Sequence",
			input: "tags: [go, yaml]\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Nested Object",
			input: `database:
  host: localhost
  port: 5432
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,

				golexer.TokenSpace,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,

				golexer.TokenSpace,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Quoted String",
			input: "name: \"Joy\"\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Single Quote",
			input: "name: 'Joy'\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Comment",
			input: "name: Joy # comment\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
			},
		},
		{
			name: "Literal Block",
			input: `text: |
  hello
  world

`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenLineEnd,
				golexer.TokenSpace,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,
				golexer.TokenSpace,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
			},
		},
		{
			name:  "Boolean",
			input: "enabled: true\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenKeyword,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "False Boolean",
			input: "enabled: false\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenKeyword,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Null",
			input: "value: null\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenKeyword,
				golexer.TokenLineEnd,
			},
		},
	}

	settings := golexer.Settings{
		Keywords: [][]byte{
			[]byte("true"),
			[]byte("false"),
			[]byte("null"),
			[]byte("~"),
		},

		Indentations: []golexer.Delimiter{
			{
				Start: []byte(`"`),
				End:   []byte(`"`),
			},
			{
				Start: []byte(`'`),
				End:   []byte(`'`),
			},
			{
				Start: []byte(`"""`),
				End:   []byte(`"""`),
			},
			{
				Start: []byte(`'''`),
				End:   []byte(`'''`),
			},
			{
				Start: []byte("#"),
				End:   []byte("\n"),
			},
			{
				Start: []byte("|"),
				End:   []byte("\n\n"),
			},
		},

		LineEnd: []byte{
			'\n',
		},

		Operators: [][]byte{
			{':'},
			{'-'},
			{'['},
			{']'},
			{'{'},
			{'}'},
			{'?'},
			{'&'},
			{'*'},
			{'|'},
			{'>'},
			{','},
			{'<', '<', ':'},
		},

		RegisterSpaces: true,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := golexer.New([]byte(tt.input), settings)

			tokens, err := lexer.Lex()
			if err != nil {
				t.Log(tokens.String())
				t.Fatal(err)
			}

			if len(tokens) != len(tt.expected) {
				t.Log(tokens.String())
				t.Fatalf("expected %d tokens, got %d", len(tt.expected), len(tokens))
			}

			for i, expected := range tt.expected {
				if tokens[i].Type != expected {
					t.Log(tokens.String())
					t.Fatalf(
						"token %d: expected %v, got %v",
						i,
						expected,
						tokens[i].Type,
					)
				}
			}
		})
	}
}
