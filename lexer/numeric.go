package lexer

func (lex *Lexer) readDecimalDigitsAfterFirstDigit() Kind {
	for lex.pos < lex.end {
		d := lex.runes[lex.pos]
		if d >= '0' && d <= '9' {
			lex.advanceN(1)
		} else {
			break
		}
	}
	return DECIMAL
}
