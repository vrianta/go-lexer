package golexer

import "slices"

func (l *lexer) isOperator() bool {
	for _, op := range l.Settings.Operators {
		if l.matchByte(op) {
			return true
		}
	}
	return false
}

func (l *lexer) isAccessor() bool {
	for _, op := range l.Settings.Accessors {
		if l.matchByte(op) {
			return true
		}
	}
	return false
}

func (l *lexer) isLineEnd() bool {
	c := l.peek()

	return slices.Contains(l.Settings.LineEnd, c)
}

// checking if the current byte is a letter or not
func (l *lexer) isLetter() bool {
	if l.eof() {
		return false
	}
	b := l.peek()
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z')
}
