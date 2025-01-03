package lexer

func (lex *Lexer) readStringLiteral() Kind {
	quote := lex.runes[lex.pos]
	lex.advanceN(1) // skip beginning quote

	matched := false
	var b rune
	for ; lex.pos < lex.end; lex.advanceN(1) {
		if b = lex.runes[lex.pos]; b == quote || b == '\r' || b == '\n' {
			matched = true
			break
		}
	}

	if matched {
		lex.advanceN(1)

		switch b {
		case quote:
			return STRING
		case '\r', '\n':
			return UNDETERMINED
		}
	}

	// maybe unterminated string and just skip
	lex.advanceN(1)
	return UNDETERMINED
}
