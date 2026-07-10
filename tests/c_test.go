package tests

import (
	"testing"

	"github.com/vrianta/golexer/v1"
)

func TestCLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []golexer.TokenType
	}{
		{
			name:  "Variable Declaration",
			input: "int a = 10;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Pointer",
			input: "char *ptr;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Function Call",
			input: "printf(\"Hello\");\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenIndent,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
				golexer.TokenOperator,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Struct Access",
			input: "person.age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "If Statement",
			input: `if (a >= 10) {
}
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenLineEnd,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Single Line Comment",
			input: `// hello world
`,
			expected: []golexer.TokenType{
				golexer.TokenIndent,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenDedent,
			},
		},
		{
			name: "Multi Line Comment",
			input: `/* hello
world */
`,
			expected: []golexer.TokenType{
				golexer.TokenIndent,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenLineEnd,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "For Loop",
			input: `for(int i=0;i<10;i++){
}
`,
			expected: []golexer.TokenType{
				golexer.TokenIndent,     // for(
				golexer.TokenIdentifier, // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // i
				golexer.TokenOperator,   // =
				golexer.TokenLiteral,    // 0
				golexer.TokenOperator,   // ;
				golexer.TokenLiteral,    // i
				golexer.TokenOperator,   // <
				golexer.TokenLiteral,    // 10
				golexer.TokenOperator,   // ;
				golexer.TokenLiteral,    // i
				golexer.TokenOperator,   // ++
				golexer.TokenDedent,     // )
				golexer.TokenIndent,     // {
				golexer.TokenLineEnd,    // \n
				golexer.TokenDedent,     // }
				golexer.TokenLineEnd,    // \n
			},
		},
	}

	settings := golexer.Settings{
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
				Start: []byte("/*"),
				End:   []byte("*/"),
			},
			{
				Start: []byte("//"),
				End:   []byte("\n"),
			},
			{
				Start: []byte("for("),
				End:   []byte(")"),
			},
			{
				Start: []byte{'{'},
				End:   []byte{'}'},
			},
		},
		LineEnd: []byte{
			'\n',
		},
		Operators: [][]byte{
			[]byte("=="),
			[]byte("!="),
			[]byte(">="),
			[]byte("<="),
			[]byte("++"),
			[]byte("--"),
			[]byte("&&"),
			[]byte("||"),
			[]byte("->"),

			[]byte("="),
			[]byte("+"),
			[]byte("-"),
			[]byte("*"),
			[]byte("/"),
			[]byte("%"),
			[]byte(">"),
			[]byte("<"),
			[]byte("&"),
			[]byte("|"),
			[]byte("^"),
			[]byte("!"),
			[]byte("."),
			[]byte(","),
			[]byte("("),
			[]byte(")"),
			[]byte("{"),
			[]byte("}"),
			[]byte("["),
			[]byte("]"),
			[]byte(";"),
		},
		RegisterSpaces: true,
		RegisterTabs:   true,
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
