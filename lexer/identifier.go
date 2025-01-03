package lexer

import "unicode"

// Returns text of the identifier, minus its first char.
func (lex *Lexer) identifierNameHandler() string {
	// Caller guarantees not at EOF, and next byte is ASCII.
	lex.advanceN(1)
	afterFirst := lex.pos

	for ; lex.pos < lex.end; lex.advanceN(1) {
		if !isIdentifierContinue(lex.runes[lex.pos]) {
			return string(lex.runes[afterFirst:lex.pos])
		}
	}

	// ensure that lex.pos == lex.end
	return string(lex.runes[afterFirst:])
}

// source: unicode UAX31-D1
func isIdentifierStart(r rune) bool {
	// handle IdentifierStart except for \ UnicodeEscapeSequence
	return (r == '$' || r == '-') ||
		(unicode.Is(unicode.L, r) ||
			unicode.Is(unicode.Nl, r) ||
			unicode.Is(unicode.Other_ID_Start, r)) &&
			!unicode.Is(unicode.Pattern_Syntax, r) &&
			!unicode.Is(unicode.Pattern_White_Space, r)
}

func isIdentifierContinue(r rune) bool {
	return isIdentifierStart(r) ||
		(unicode.Is(unicode.Mn, r) ||
			unicode.Is(unicode.Mc, r) ||
			unicode.Is(unicode.Nd, r) ||
			unicode.Is(unicode.Pc, r) ||
			unicode.Is(unicode.Other_ID_Continue, r)) &&
			!unicode.Is(unicode.Pattern_Syntax, r) &&
			!unicode.Is(unicode.Pattern_White_Space, r)
}
