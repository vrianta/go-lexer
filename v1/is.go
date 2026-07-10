package golexer

import "slices"

func (l *lexer) isOperator() bool {
	for _, op := range l.Settings.Operators {
		if l.matchByte(op) {
			l.lastByte = op
			return true
		}
	}
	return false
}

func (l *lexer) isAnnotation() bool {
	for _, at := range l.Settings.Annotations {
		if l.matchByte(at) {
			l.lastByte = at
			return true
		}
	}
	return false
}

func (l *lexer) isSeperator() bool {
	for _, sp := range l.Settings.Separators {
		if l.matchByte(sp) {
			l.lastByte = sp
			return true
		}
	}
	return false
}

func (l *lexer) isAccessor() bool {
	for _, ac := range l.Settings.Accessors {
		if l.matchByte(ac) {
			l.lastByte = ac
			return true
		}
	}
	return false
}

func (l *lexer) isIndent() bool {
	for _, op := range l.Settings.Indentations {
		if l.matchByte(op.Start) {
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
