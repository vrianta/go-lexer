package golexer

func (l *lexer) CreateIdentifier() {
	start := l.pos
	for !l.eof() {
		d := l.peek()
		if d == _Space || d == _Tab { // means there is a space break and Identifier needs to stop
			defer l.CreateWhiteSpaces()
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

		if l.isIndent() {
			defer l.CreateIndent()
			break
		}

		if l.isAnnotation() {
			defer l.createAnnotations()
			break
		}
		if l.isSeperator() {
			defer l.CreateSeparator()
			break
		}

		if l.isAccessor() {
			defer l.CreateAccessor()
			break
		}

		if l.isOperator() {
			defer l.CreateOperator()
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

func (l *lexer) CreateOperator() {

	l.emit(TokenOperator, l.lastByte)

	for range l.lastByte {
		l.advance()
	}

	if !l.isLetter() {
		l.CreateLiteral()
	}

	l.lastByte = []byte{}
}

func (l *lexer) CreateSeparator() {

	l.emit(TokenSeparator, l.lastByte)

	for range l.lastByte {
		l.advance()
	}

	if !l.isLetter() {
		l.CreateLiteral()
	}

	l.lastByte = []byte{}
}

func (l *lexer) createAnnotations() {

	l.emit(TokenAnnotation, l.lastByte)

	for range l.lastByte {
		l.advance()
	}

	if l.isLetter() {
		l.CreateIdentifier()
	}

	l.lastByte = []byte{}
}

func (l *lexer) CreateAccessor() {
	l.emit(TokenAccessor, l.lastByte)

	for range l.lastByte {
		l.advance()
	}

	if !l.isLetter() {
		l.CreateLiteral()
	}

	l.lastByte = []byte{}
}

func (l *lexer) CreateKeyword() bool {
	for _, op := range l.Settings.Keywords {
		if l.matchByte(op) {
			l.emit(TokenKeyword, op)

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
			defer l.CreateWhiteSpaces()
			break
		}
		if l.isLineEnd() {
			// l.emit(TokenLiteral, l.data[start:l.pos])
			defer l.CreateLineEnd()
			break
		}

		if l.CreateIndent() {
			return
		}

		if l.isAnnotation() {
			defer l.createAnnotations()
			break
		}

		if l.isSeperator() {
			defer l.CreateSeparator()
			break
		}

		if l.isAccessor() {
			defer l.CreateAccessor()
			break
		}

		if l.isOperator() {
			defer l.CreateLiteral()
			defer l.CreateOperator()
			break
		}

		l.advance()
	}
	if start != l.pos {
		l.emit(TokenLiteral, l.data[start:l.pos])
	}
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

		// Opening delimiter.
		l.emit(TokenIndent, d.Start)

		for range d.Start {
			l.advance()
		}

		// Beginning of the block.
		startPos := l.pos
		startLine := l.line
		startCol := l.col

		// Find the matching end delimiter.
		for !l.eof() {
			if l.matchByte(d.End) {
				endPos := l.pos
				endLine := l.line
				endCol := l.col

				// Lex the content between the delimiters.
				sub := New(l.data[startPos:endPos], l.Settings)
				sub.line = startLine
				sub.col = startCol

				tokens, err := sub.Lex()
				if err != nil {
					return false
				}

				l.tokens = append(l.tokens, tokens...)

				// Emit closing delimiter.
				l.emit(TokenDedent, d.End)

				// Jump to the end delimiter.
				l.pos = endPos
				l.line = endLine
				l.col = endCol

				// Consume the end delimiter.
				for range d.End {
					l.advance()
				}

				return true
			}

			l.advance()
		}

		// Unterminated delimiter.
		return false
	}

	return false
}
