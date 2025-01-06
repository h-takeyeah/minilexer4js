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
	return lex.checkAfterNumericLiteral(DECIMAL)
}

// 12.9.3 Numeric Literals
// The SourceCharacter immediately following a NumericLiteral must not be
// and IdentifierStart or DecimalDigit.
// e.g. **3in** is an error and not the two input elements **3** and **in**.
func (lex *Lexer) checkAfterNumericLiteral(kind Kind) Kind {
	if lex.pos == lex.end {
		return kind
	}
	lex.advanceN(1)
	nextByte := lex.runes[lex.pos]
	if !isIdentifierContinue(nextByte) {
		return kind
	}

	// invalid
	for {
		if lex.pos < lex.end && isIdentifierStart(lex.runes[lex.pos]) {
			lex.advanceN(1)
		} else {
			break
		}
	}
	return UNDETERMINED
}
