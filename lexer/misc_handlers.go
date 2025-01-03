package lexer

func (lex *Lexer) handleBooleanLiteral() Kind {
	firstRune := lex.runes[lex.pos]
	restRunes := lex.identifierNameHandler()

	if firstRune == 'f' && restRunes == "alse" {
		return FALSE
	} else if firstRune == 't' && restRunes == "rue" {
		return TRUE
	}

	return IDENTIFIER
}
