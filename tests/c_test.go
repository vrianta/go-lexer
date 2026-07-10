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
				golexer.TokenKeyword, // int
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
				golexer.TokenIdentifier, // printf
				golexer.TokenIndent,     // (
				golexer.TokenIndent,     // "
				golexer.TokenIdentifier, // Hello
				golexer.TokenDedent,     // "
				golexer.TokenDedent,     // )
				golexer.TokenOperator,   // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Struct Access",
			input: "person.age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // person
				golexer.TokenAccessor,   //  .
				golexer.TokenIdentifier, // age
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenLiteral,    // 20
				golexer.TokenOperator,   // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name: "If Statement",
			input: `if (a >= 10) {
}
`,
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // if
				golexer.TokenSpace,
				golexer.TokenIndent, // (
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator,
				golexer.TokenSpace,
				golexer.TokenLiteral,
				golexer.TokenDedent, // )
				golexer.TokenSpace,
				golexer.TokenIndent, // {
				golexer.TokenLineEnd,
				golexer.TokenDedent, // }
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
				golexer.TokenKeyword,    // for
				golexer.TokenIndent,     // (
				golexer.TokenKeyword,    // int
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
				golexer.TokenLineEnd,
				golexer.TokenDedent, // }
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "While Loop",
			input: "while (count < 10) {\n}\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // while
				golexer.TokenSpace,
				golexer.TokenIndent, // (
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator, // <
				golexer.TokenSpace,
				golexer.TokenLiteral, // 10
				golexer.TokenDedent,  // )
				golexer.TokenSpace,
				golexer.TokenIndent, // {
				golexer.TokenLineEnd,
				golexer.TokenDedent, // }
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Return Statement",
			input: "return value;\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // return
				golexer.TokenSpace,
				golexer.TokenIdentifier, // value
				golexer.TokenOperator,   // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Else Statement",
			input: "else {\n}\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // else
				golexer.TokenSpace,
				golexer.TokenIndent, // {
				golexer.TokenLineEnd,
				golexer.TokenDedent, // }
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Function Declaration",
			input: "int add(int a, int b) {\n}\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // add
				golexer.TokenIndent,     // (
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // a
				golexer.TokenSeparator,  // ,
				golexer.TokenSpace,      //
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // b
				golexer.TokenDedent,     // )
				golexer.TokenSpace,      //
				golexer.TokenIndent,     // {
				golexer.TokenLineEnd,    // \n
				golexer.TokenDedent,     // }
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Array Declaration",
			input: "int numbers[10];\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // int
				golexer.TokenSpace,
				golexer.TokenIdentifier, // numbers
				golexer.TokenOperator,   // [
				golexer.TokenLiteral,    // 10
				golexer.TokenOperator,   // ]
				golexer.TokenOperator,   // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Struct Declaration",
			input: "struct Person {\n};\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // struct
				golexer.TokenSpace,
				golexer.TokenIdentifier, // Person
				golexer.TokenSpace,
				golexer.TokenIndent, // {
				golexer.TokenLineEnd,
				golexer.TokenDedent,   // }
				golexer.TokenOperator, // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Logical Expression",
			input: "if (enabled && ready) {\n}\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // if
				golexer.TokenSpace,
				golexer.TokenIndent, // (
				golexer.TokenIdentifier,
				golexer.TokenSpace,
				golexer.TokenOperator, // &&
				golexer.TokenSpace,
				golexer.TokenIdentifier,
				golexer.TokenDedent, // )
				golexer.TokenSpace,
				golexer.TokenIndent, // {
				golexer.TokenLineEnd,
				golexer.TokenDedent, // }
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Increment",
			input: "count++;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // count
				golexer.TokenOperator,   // ++
				golexer.TokenOperator,   // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Pointer Member Access",
			input: "person->age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // person
				golexer.TokenAccessor,   // ->
				golexer.TokenIdentifier, // age
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenLiteral,    // 20
				golexer.TokenOperator,   // ;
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
				Start: []byte("("),
				End:   []byte(")"),
			},
			{
				Start: []byte{'{'},
				End:   []byte{'}'},
			},
		},
		Accessors: [][]byte{
			{'-', '>'},
			{'.'},
		},
		Separators: [][]byte{
			{','},
		},
		LineEnd: []byte{
			'\n',
		},
		Keywords: [][]byte{
			[]byte("if"),
			[]byte("else"),
			[]byte("switch"),
			[]byte("case"),
			[]byte("default"),

			[]byte("for"),
			[]byte("while"),
			[]byte("do"),

			[]byte("break"),
			[]byte("continue"),
			[]byte("return"),
			[]byte("goto"),

			[]byte("struct"),
			[]byte("union"),
			[]byte("enum"),
			[]byte("typedef"),

			[]byte("const"),
			[]byte("static"),
			[]byte("extern"),
			[]byte("volatile"),
			[]byte("register"),

			[]byte("sizeof"),

			[]byte("int"),
			[]byte("float"),

			[]byte("new"),
			[]byte("delete"),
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
