package main

import (
	"fmt"
	"unicode"
)

func main() {
	input := "{}"
	fmt.Println(input)
}

type Lexer struct {
	source string
	runes  []rune
}

func NewLexer(source string) Lexer {
	return Lexer{source: source, runes: []rune(source)}
}

func (l *Lexer) ReadNextToken() {}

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

type Kind int

const ()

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
