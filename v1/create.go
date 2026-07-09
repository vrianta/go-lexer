package golexer

func (l *lexer) CreateIdentifier() {
	start := l.pos
	for !l.eof() {
		d := l.peek()
		if d == _Space || d == _Tab { // means there is a space break and Identifier needs to stop
			defer l.advance()
			break
		}

		if l.isLineEnd() { // means line is ending here and the line inding is mentioned by the Settings
			defer l.CreateLineEnd()
			break
		}

		if d == '\n' {
			defer l.advance()
			break
		}

		if l.isOperator() {
			break
		}

		l.advance()
	}

	if start != l.pos {
		// identifier := l.data[start:l.pos]
		l.emit(TokenIdentifier, l.data[start:l.pos])
	}
	// l.advance()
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

func (l *lexer) CreateLiteral() {
	start := l.pos

	for !l.eof() {
		d := l.peek()
		if d == _Space || d == _Tab { // means there is a space break and Identifier needs to stop
			defer l.advance()
			break
		}
		if l.isLineEnd() {
			l.emit(TokenLiteral, l.data[start:l.pos])
			l.CreateLineEnd()
			return
		}

		if l.isOperator() {
			defer l.CreateLiteral()
			defer l.CreateOperator()
			break
		}

		l.advance()
	}

	l.emit(TokenLiteral, l.data[start:l.pos])
}

func (l *lexer) CreateLineEnd() {
	c := l.peek()

	l.emit(TokenLineEnd, []byte{c})
	l.line++
	l.col = 0
	l.advance()
}

func (l *lexer) CreateWhiteSpaces() bool {
	if l.eof() {
		return true
	}

	c := l.peek()
	if c == _Space {
		if l.Settings.RegisterSpaces {
			l.emit(TokenSpace, []byte{c})

		}
		l.advance()
		return true
	}
	if c == _Tab {
		if l.Settings.RegisterTabs {
			l.emit(TokenTab, []byte{c})
		}
		l.advance()
		return true
	}
	return false
}

func (l *lexer) CreateIndent() bool {
	for _, d := range l.Settings.Indentations {
		if !l.matchByte(d.Start) {
			continue
		}

		l.emit(TokenIndent, d.Start)

		for range d.Start {
			// if l.peek() == '\n' {
			// 	l.CreateLineEnd()
			// }
			l.advance()
		}

		for !l.eof() {
			if l.matchByte(d.End) {
				l.emit(TokenDedent, d.End)

				for range d.End {
					// if l.peek() == '\n' {
					// 	l.CreateLineEnd()
					// }
					l.advance()
				}

				return true
			}

			switch {
			case l.CreateIndent():
			case l.CreateOperator():
			case l.isLetter():
				l.CreateIdentifier()
			case l.isLineEnd():
				l.CreateLineEnd()
			case l.CreateWhiteSpaces():
			default:
				l.CreateLiteral()
			}
		}

		return true
	}

	return false
}
