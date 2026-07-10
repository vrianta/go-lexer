package tests

import (
	"testing"

	"github.com/vrianta/golexer/v1"
)

func TestCppLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []golexer.TokenType
	}{
		{
			name:  "Variable Declaration",
			input: "int value = 10;\n",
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
			name:  "Class Member Access",
			input: "person.age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenAccessor,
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
			name:  "Pointer Member Access",
			input: "person->age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenAccessor,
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
			name:  "Namespace Access",
			input: "std::cout << value;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenAccessor,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Method Call",
			input: "person.getName();\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenAccessor,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenOperator,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Class Declaration",
			input: `class Person {
};
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenLineEnd,
				golexer.TokenDedent,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Constructor",
			input: `Person() {
}
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIndent,
				golexer.TokenLineEnd,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Pointer Declaration",
			input: "Person *person;\n",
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
			name:  "Reference Declaration",
			input: "Person &person = value;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLineEnd,
			},
		},
		{
			name: "Single Line Comment",
			input: `// C++ comment
`,
			expected: []golexer.TokenType{
				golexer.TokenIndent,     // //
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // c
				golexer.TokenOperator,   // ++
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // comment
				golexer.TokenDedent,     // \n
			},
		},
		{
			name: "For Loop",
			input: `for(int i=0;i<10;i++){
}
`,
			expected: []golexer.TokenType{
				golexer.TokenIndent,
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenOperator,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenLiteral,
				golexer.TokenOperator,
				golexer.TokenDedent,
				golexer.TokenIndent,
				golexer.TokenLineEnd,
				golexer.TokenDedent,
				golexer.TokenLineEnd,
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

		Accessors: [][]byte{
			[]byte("->"),
			[]byte("::"),
			[]byte("."),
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
			[]byte("<<"),
			[]byte(">>"),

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
				t.Fatalf(
					"expected %d tokens, got %d",
					len(tt.expected),
					len(tokens),
				)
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
