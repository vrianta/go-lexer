package golexer

func (l *lexer) isLineEnd() bool {
	for _, ln := range l.Settings.LineEnd {
		c := l.peek()

		if c == ln {
			return true
		}
	}

	return false
}
