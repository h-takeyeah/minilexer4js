package main

import (
	"fmt"

	"example.com/minilexer4js/lexer"
)

func main() {
	for _, input := range sourceCodes {
		fmt.Printf("input[%s]\n---\n", input)
		lex := lexer.NewLexer(input)
		tokens := lexer.Tokenize(&lex)
		for _, t := range tokens {
			fmt.Printf("%s\n", t)
		}
		fmt.Println()
	}
}

var sourceCodes = []string{
	`"value"`,
	`'value'`,
	"false",
	"true",
	"falseeeeee",
	"true\naaa",
	"にほんご",
	`124 "one two four"`,
	"[]",
	`["hey yo", "what's up?"]`,
	"3in in3 345",
	"{key:1}",
	`{parent:{child:["item1","item2","item3",100]}}`,
	`{root:{nodes:[{id:"a",value:"A"},{id:"b",value:"B"}],edge:2}}`,
}
