package golexer

import "sort"

func New(data []byte, settings Settings) lexer {

	// slicing so hat we are only looking from bigger slice to smaller

	sort.Slice(settings.Indentations, func(i, j int) bool {
		return len(settings.Indentations[i].Start) >
			len(settings.Indentations[j].Start)
	})

	sort.Slice(settings.Operators, func(i, j int) bool {
		return len(settings.Operators[i]) >
			len(settings.Operators[j])
	})

	return lexer{
		data: data,
		len:  uint64(len(data)),

		pos:  0,
		line: 0,
		col:  0,

		Settings: settings,
		tokens:   make(Tokens, 0),
	}
}

type lexer struct {
	data []byte
	len  uint64

	// record
	pos  uint64
	line uint64
	col  uint64

	// settings
	Settings Settings

	// Tokens
	tokens Tokens
}

func (l *lexer) Lex() (Tokens, error) {

	for !l.eof() { // looping via
		switch {
		case l.isLineEnd():
			l.CreateLineEnd()
			continue
		case l.CreateIndent():
			continue
		case l.isLetter():
			l.CreateIdentifier()
			continue
		case l.CreateAccessor():
			continue
		case l.CreateOperator():
			continue
		case l.CreateWhiteSpaces():
			continue
		default:
			l.CreateLiteral()
			continue
		}
	}
	return l.tokens, nil

}
