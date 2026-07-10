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
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // value
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenLiteral,    // 10
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Class Member Access",
			input: "person.age = 20;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // person
				golexer.TokenAccessor,   // .
				golexer.TokenIdentifier, // age
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenLiteral,    // 20
				golexer.TokenSeparator,  //
				golexer.TokenLineEnd,    // \n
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
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Namespace Access",
			input: "std::cout << value;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // std
				golexer.TokenAccessor,   // ::
				golexer.TokenIdentifier, // cout
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // <<
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // val
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \m
			},
		},
		{
			name:  "Method Call",
			input: "person.getName();\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // person
				golexer.TokenAccessor,   // .
				golexer.TokenIdentifier, // getName
				golexer.TokenIndent,     // (
				golexer.TokenDedent,     // )
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name: "Class Declaration",
			input: `class Person {
};
`,
			expected: []golexer.TokenType{
				golexer.TokenKeyword,    // class
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // Person
				golexer.TokenSpace,      //
				golexer.TokenIndent,     // {
				golexer.TokenLineEnd,    // \n
				golexer.TokenDedent,     // }
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name: "Constructor",
			input: `Person() {
}
`,
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // Person
				golexer.TokenIndent,     // (
				golexer.TokenDedent,     // )
				golexer.TokenSpace,      //
				golexer.TokenIndent,     // {
				golexer.TokenLineEnd,    // \n
				golexer.TokenDedent,     // }
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Pointer Declaration",
			input: "Person *person;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // Person
				golexer.TokenSpace,      //
				golexer.TokenAnnotation, // *
				golexer.TokenIdentifier, // person
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Reference Declaration",
			input: "Person &person = value;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // Person
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // &
				golexer.TokenIdentifier, // person
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // value
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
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
				golexer.TokenKeyword,    // for
				golexer.TokenIndent,     // (
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      // " "
				golexer.TokenIdentifier, // i
				golexer.TokenOperator,   // =
				golexer.TokenLiteral,    // 0
				golexer.TokenSeparator,  // ;
				golexer.TokenIdentifier, // i
				golexer.TokenOperator,   // <
				golexer.TokenLiteral,    // 10
				golexer.TokenSeparator,  // ;
				golexer.TokenIdentifier, // i
				golexer.TokenOperator,   // ++
				golexer.TokenDedent,     // )
				golexer.TokenIndent,     // {
				golexer.TokenLineEnd,    // \n
				golexer.TokenDedent,     // }
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Function Arguments",
			input: "add(first, second);\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // add
				golexer.TokenIndent,     // (
				golexer.TokenIdentifier, // first
				golexer.TokenSeparator,  // ,
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // second
				golexer.TokenDedent,     // )
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Multiple Variable Declaration",
			input: "int first, second;\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword,    // int
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // first
				golexer.TokenSeparator,  // ,
				golexer.TokenSpace,
				golexer.TokenIdentifier, // second
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "Array Access",
			input: "values[index] = 10;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // values
				golexer.TokenOperator,   // [
				golexer.TokenIdentifier, // index
				golexer.TokenOperator,   // ]
				golexer.TokenSpace,
				golexer.TokenOperator, // =
				golexer.TokenSpace,
				golexer.TokenLiteral,   // 10
				golexer.TokenSeparator, // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Multiple Namespace Access",
			input: "std::chrono::seconds;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // std
				golexer.TokenAccessor,   // ::
				golexer.TokenIdentifier, // chrono
				golexer.TokenAccessor,   // ::
				golexer.TokenIdentifier, // seconds
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Chained Member Access",
			input: "user.address.city;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // user
				golexer.TokenAccessor,   // .
				golexer.TokenIdentifier, // address
				golexer.TokenAccessor,   // .
				golexer.TokenIdentifier, // city
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Chained Pointer Access",
			input: "user->address->city;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // user
				golexer.TokenAccessor,   // ->
				golexer.TokenIdentifier, // address
				golexer.TokenAccessor,   // ->
				golexer.TokenIdentifier, // city
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Logical Expression",
			input: "ready && enabled || active;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // ready
				golexer.TokenSpace,
				golexer.TokenOperator, // &&
				golexer.TokenSpace,
				golexer.TokenIdentifier, // enabled
				golexer.TokenSpace,
				golexer.TokenOperator, // ||
				golexer.TokenSpace,
				golexer.TokenIdentifier, // active
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Increment And Decrement",
			input: "first++; second--;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // first
				golexer.TokenOperator,   // ++
				golexer.TokenSeparator,  // ;
				golexer.TokenSpace,
				golexer.TokenIdentifier, // second
				golexer.TokenOperator,   // --
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,
			},
		},
		{
			name:  "Template Type",
			input: "std::vector<int> values;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // std
				golexer.TokenAccessor,   // ::
				golexer.TokenIdentifier, // vector
				golexer.TokenOperator,   // <
				golexer.TokenKeyword,    // int
				golexer.TokenOperator,   // >
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // values
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    // \n
			},
		},
		{
			name:  "New Object",
			input: "Person *person = new Person;\n",
			expected: []golexer.TokenType{
				golexer.TokenIdentifier, // Person
				golexer.TokenSpace,      //
				golexer.TokenAnnotation, // *
				golexer.TokenIdentifier, // person
				golexer.TokenSpace,      //
				golexer.TokenOperator,   // =
				golexer.TokenSpace,      //
				golexer.TokenKeyword,    // new
				golexer.TokenSpace,      //
				golexer.TokenIdentifier, // Person
				golexer.TokenSeparator,  // ;
				golexer.TokenLineEnd,    //\n
			},
		},
		{
			name:  "Delete Object",
			input: "delete person;\n",
			expected: []golexer.TokenType{
				golexer.TokenKeyword, // delete
				golexer.TokenSpace,
				golexer.TokenIdentifier, // person
				golexer.TokenSeparator,  // ;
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
		Separators: [][]byte{
			{','},
			{';'},
		},
		Accessors: [][]byte{
			[]byte("->"),
			[]byte("::"),
			[]byte("."),
		},

		Annotations: [][]byte{
			[]byte("*"),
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
			[]byte("class"),
		},
		Operators: [][]byte{
			[]byte("<<"),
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
