package lexer

func (lex *Lexer) handleBooleanLiteral() Kind {
	firstRune := lex.runes[lex.pos]
	restRunes := lex.identifierNameHandler()

	if firstRune == 'f' && restRunes == "alse" {
		return FALSE
	} else if firstRune == 't' && restRunes == "rue" {
		return TRUE
	}

	// TODO: if fail, continue doing assuming it is identifier
	// (or hand over everything to identifierNameHandler)
	if lex.pos < lex.end {
		lex.advanceN(1) // skip
	}
	return UNDETERMINED
}
