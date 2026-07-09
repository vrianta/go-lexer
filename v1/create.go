package golexer

func (l *lexer) CreateIdentifier() {
	start := l.pos
	for !l.eof() {
		d := l.peek()
		if l.peek() == _Space || d == _Tab || d == '\n' { // means there is a space break and Identifier needs to stop
			break
		}

		if l.isLineEnd() { // means line is ending here and the line inding is mentioned by the Settings
			break
		}

		l.advance()
	}

	if start != l.pos {
		// identifier := l.data[start:l.pos]
		l.emit(TokenIdentifier, l.data[start:l.pos])
	}
	l.advance()
}

func (l *lexer) CreateOperator() bool {
	for _, op := range l.Settings.Operators {
		if l.matchByte(op) {
			l.emit(TokenOperator, op)

			for range op {
				l.advance()
			}

			return true
		}
	}

	return false
}
