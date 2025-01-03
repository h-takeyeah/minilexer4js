package lexer

import (
	"unicode"
)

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
	token := Token{
		Kind:  kind,
		Start: start,
		End:   lex.pos,
		Value: string(lex.runes[start:lex.pos]),
	}
	return token
}

func (lex *Lexer) readNextToken() Kind {
	if lex.pos >= lex.end {
		return EOF
	}
	if r := lex.runes[lex.pos]; r <= 255 {
		switch r {
		case '"', '\'':
			return lex.readStringLiteral()
		default:
			return UNDETERMINED
		}
	} else {
		return UNDETERMINED
	}
}

// source: unicode UAX31-D1
func is_identifier_start(r rune) bool {
	// handle IdentifierStart except for \ UnicodeEscapeSequence
	return (r == '$' || r == '-') ||
		(unicode.Is(unicode.L, r) ||
			unicode.Is(unicode.Nl, r) ||
			unicode.Is(unicode.Other_ID_Start, r)) &&
			!unicode.Is(unicode.Pattern_Syntax, r) &&
			!unicode.Is(unicode.Pattern_White_Space, r)
}

func is_identifier_continue(r rune) bool {
	return is_identifier_start(r) ||
		(unicode.Is(unicode.Mn, r) ||
			unicode.Is(unicode.Mc, r) ||
			unicode.Is(unicode.Nd, r) ||
			unicode.Is(unicode.Pc, r) ||
			unicode.Is(unicode.Other_ID_Continue, r)) &&
			!unicode.Is(unicode.Pattern_Syntax, r) &&
			!unicode.Is(unicode.Pattern_White_Space, r)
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
