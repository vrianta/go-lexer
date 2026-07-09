package main

import (
	"github.com/vrianta/golexer/v1"
)

func main() {
	lexer := golexer.New([]byte("test1 := \"test2\" \n var2 = 4"), golexer.Settings{
		LineEnd: []byte{
			';',
			'\n',
		},
		Operators: [][]byte{
			{'='},
			{':', '='},
		},
	})
	if Tokens, err := lexer.Lex(); err == nil {
		Tokens.Print()
		// t := Tokens[0]
	}

}
