package golexer

import (
	"testing"
)

func TestYAMLLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []TokenType
	}{
		{
			name:  "Simple Mapping",
			input: "name: Joy\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,
			},
		},
		{
			name:  "Integer",
			input: "port: 5432\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenLiteral,
				TokenLineEnd,
			},
		},
		{
			name:  "Float",
			input: "version: 1.0\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenLiteral,
				TokenLineEnd,
			},
		},
		{
			name:  "Boolean",
			input: "enabled: true\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,
			},
		},
		{
			name: "Sequence",
			input: `languages:
- Go
- Rust
`,
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenLineEnd,

				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,

				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,
			},
		},
		{
			name:  "Flow Sequence",
			input: "tags: [go, yaml]\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenOperator,
				TokenLiteral,
				TokenOperator,
				TokenSpace,
				TokenLiteral,
				TokenOperator,
				TokenLineEnd,
			},
		},
		{
			name: "Nested Object",
			input: `database:
  host: localhost
  port: 5432
`,
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenLineEnd,

				TokenSpace,
				TokenSpace,
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,

				TokenSpace,
				TokenSpace,
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenLiteral,
				TokenLineEnd,
			},
		},
		{
			name:  "Quoted String",
			input: "name: \"Joy\"\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenOperator,
				TokenLiteral,
				TokenOperator,
				TokenLineEnd,
			},
		},
		{
			name:  "Single Quote",
			input: "name: 'Joy'\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIndent,
				TokenIdentifier,
				TokenDedent,
				TokenLineEnd,
			},
		},
		{
			name:  "Comment",
			input: "name: Joy # comment\n",
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIdentifier,
				TokenSpace,
				TokenIndent,
				TokenSpace,
				TokenIdentifier,
				TokenDedent,
			},
		},
		{
			name: "Literal Block",
			input: `text: |
  hello
  world

`,
			expected: []TokenType{
				TokenIdentifier,
				TokenOperator,
				TokenSpace,
				TokenIndent,
				TokenLineEnd,
				TokenSpace,
				TokenSpace,
				TokenIdentifier,
				TokenLineEnd,
				TokenSpace,
				TokenSpace,
				TokenIdentifier,
				TokenDedent,
			},
		},
	}

	settings := Settings{
		Indentations: []Delimiter{
			// {
			// 	Start: []byte(`"`),
			// 	End:   []byte(`"`),
			// },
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
			{'"'},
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
			lexer := New([]byte(tt.input), settings)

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
