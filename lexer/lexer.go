package lexer

type Lexer struct {
	source string
	runes  []rune
	pos    int
	end    int
}

func NewLexer(source string) Lexer {
	runes := []rune(source)
	return Lexer{source: source, runes: runes, pos: 0, end: len(runes)}
}

func Tokenize(lex *Lexer) []Token {
	tokens := make([]Token, 0)
	for {
		token := lex.nextToken()
		tokens = append(tokens, token)
		if token.Kind == EOF {
			break
		}
	}
	return tokens
}

func (lex *Lexer) advanceN(n int) {
	lex.pos += n
}

func (lex *Lexer) nextToken() Token {
	start := lex.pos
	kind := lex.readNextToken()

	return Token{
		Kind:  kind,
		Start: start,
		End:   lex.pos,
		Value: string(lex.runes[start:lex.pos]),
	}
}

func (lex *Lexer) readNextToken() Kind {
	if lex.pos >= lex.end {
		return EOF
	}
	r := lex.runes[lex.pos]
	if r <= 255 {
		switch r {
		case '1', '2', '3', '4', '5', '6', '7':
			return lex.readDecimalDigitsAfterFirstDigit()
		case '"', '\'':
			return lex.readStringLiteral()
		case '(':
			lex.advanceN(1)
			return L_PAREN
		case ')':
			lex.advanceN(1)
			return R_PAREN
		case ',':
			lex.advanceN(1)
			return COMMA
		case '[':
			lex.advanceN(1)
			return L_BRACK
		case ']':
			lex.advanceN(1)
			return R_BRACK
		case '{':
			lex.advanceN(1)
			return L_CURLY
		case '}':
			lex.advanceN(1)
			return R_CURLY
		case ':':
			lex.advanceN(1)
			return COLON
		case ';':
			lex.advanceN(1)
			return SEMI_COLON
		case 'f', 't':
			return lex.handleBooleanLiteral()
		case '\n', '\r', '\t', ' ':
			lex.advanceN(1)
			return SKIP
		}
	}

	if len(lex.identifierNameHandler()) > 0 {
		return IDENTIFIER
	}

	// to avoid infinite loop, give up tokenization and just skip it
	lex.advanceN(1)
	return UNDETERMINED

}

// EBNF
// ObjectLiteral ::= "{" "}"
//                 | "{" PropertyDefinitionList "}"
//                 | "{" PropertyDefinitionList "," "}"
// PropertyDefinitionList ::= PropertyDefinition ("," PropertyDefinition)*
//
// LiteralPropertyName ::= IdentifierName | StringLiteral | NumericLiteral
//
// IdentifierName ::= IdentifierStart (IdentifierPart)*
// IdentifierStart ::= IdentifierStartChar | \ UnicodeEscapeSequence
// IdentifierStartChar ::= UnicodeIDStart | $ | -
// IdentifierPart ::= IdentifierPartChar | \ UnicodeEscapeSequence
// IdentifierPartChar ::= UnicodeIDContinue | $
