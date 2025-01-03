package main

import (
	"fmt"

	"example.com/minilexer4js/lexer"
)

func main() {
	input := `"value"`
	lex := lexer.NewLexer(input)
	tokens := lexer.Tokenize(&lex)
	for _, t := range tokens {
		fmt.Printf("%s\n", t)
	}
}
