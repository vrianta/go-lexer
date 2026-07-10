package main

import (
	"fmt"
	"os"

	"github.com/vrianta/golexer/v1"
)

func main() {
	data, err := os.ReadFile("sample.yml")
	if err != nil {
		_ = fmt.Errorf("Failed to read test.lexer.txt")
		return
	}
	lexer := golexer.New(data, golexer.Settings{
		Indentations: []golexer.Delimiter{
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
	})
	if Tokens, err := lexer.Lex(); err == nil {
		Tokens.Print()
		// t := Tokens[0]
	}

}
