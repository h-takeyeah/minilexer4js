//go:build ignore

package main

import (
	"fmt"
	"strconv"
	"unicode"
)

type Parser struct {
	text   []rune
	pos    int
	length int
}

func NewParser(text string) *Parser {
	return &Parser{text: []rune(text), pos: 0, length: len([]rune(text))}
}

func (p *Parser) Parse() (interface{}, error) {
	return p.parseValue()
}

func (p *Parser) skipWhitespace() {
	for p.pos < p.length && unicode.IsSpace(p.text[p.pos]) {
		p.pos++
	}
}

func (p *Parser) parseValue() (interface{}, error) {
	p.skipWhitespace()
	if p.pos >= p.length {
		return nil, fmt.Errorf("Unexpected end of input")
	}

	switch p.text[p.pos] {
	case '{':
		return p.parseObject()
	case '[':
		return p.parseArray()
	case '\'', '"':
		return p.parseString()
	case 't':
		if p.matchKeywordASCII("true") {
			p.pos += 4
			return true, nil
		}
	case 'f':
		if p.matchKeywordASCII("false") {
			p.pos += 5
			return false, nil
		}
	case 'n':
		if p.matchKeywordASCII("null") {
			p.pos += 4
			return nil, nil
		}
	}

	if unicode.IsDigit(p.text[p.pos]) || p.text[p.pos] == '-' {
		return p.parseNumber()
	}

	return nil, fmt.Errorf("Invalid syntax at position %d", p.pos)
}

func (p *Parser) parseObject() (map[string]interface{}, error) {
	result := make(map[string]interface{})
	p.pos++ // skip '{'

	for {
		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Reached end of input while parsing object")
		}
		if p.text[p.pos] == '}' {
			p.pos++
			return result, nil
		}

		key, err := p.parseIdentifier()
		if err != nil {
			return nil, err
		}
		p.skipWhitespace()

		// skip colon
		if p.pos >= p.length || p.text[p.pos] != ':' {
			return nil, fmt.Errorf("Expected ':' after key at position %d", p.pos)
		}
		p.pos++

		value, err := p.parseValue()
		if err != nil {
			return nil, fmt.Errorf("Error while parsing object: %v", err)
		}
		result[key] = value
		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Reached end of input while parsing object")
		}
		if p.text[p.pos] == '}' {
			p.pos++
			return result, nil
		} else if p.text[p.pos] == ',' {
			p.pos++
			continue
		} else {
			return nil, fmt.Errorf("Expected ',' or '}' at position %d", p.pos)
		}
	}
}

func (p *Parser) parseArray() ([]interface{}, error) {
	result := make([]interface{}, 0)
	p.pos++ // skip '['

	for {
		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Reached to end of input while parsing array")
		}

		if p.text[p.pos] == ']' {
			p.pos++
			return result, nil
		}

		value, err := p.parseValue()
		if err != nil {
			return nil, fmt.Errorf("Error while parsing array: %v", err)
		}
		result = append(result, value)

		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Reached to end of input while parsing array")
		}

		if p.text[p.pos] == ',' {
			p.pos++
		}
	}
}

func (p *Parser) parseIdentifier() (string, error) {
	start := p.pos
	for p.pos < p.length && (unicode.IsLetter(p.text[p.pos]) || unicode.IsDigit(p.text[p.pos])) {
		p.pos++
	}
	if start == p.pos {
		return "", fmt.Errorf("Invalid identifier at position %d", p.pos)
	}
	return string(p.text[start:p.pos]), nil
}

func (p *Parser) parseString() (string, error) {
	quote := p.text[p.pos]
	p.pos++
	start := p.pos

	for p.pos < p.length {
		if p.text[p.pos] == '\\' {
			p.pos += 2
			continue
		}
		if p.text[p.pos] == quote {
			result := string(p.text[start:p.pos])
			p.pos++
			return result, nil
		}
		p.pos++
	}

	return "", fmt.Errorf("Unterminated string at position %d", p.pos)
}

func (p *Parser) parseNumber() (int64, error) {
	start := p.pos
	for p.pos < p.length {
		// TODO: float
		if !unicode.IsDigit(p.text[p.pos]) && p.text[p.pos] != '-' {
			break
		}
		p.pos++
	}
	num_str := string(p.text[start:p.pos])
	num, err := strconv.ParseInt(num_str, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%v at position %d", err, start)
	}
	return num, nil
}

func (p *Parser) matchKeywordASCII(keyword string) bool {
	if p.pos+len(keyword) > p.length {
		return false
	}

	for i, c := range keyword {
		if p.text[p.pos+i] != rune(c) {
			return false
		}
	}

	return true
}

func main() {
	js_obj_strs := []string{
		`{key1:"hello world"}`,
		"{singlequote:'hello world'}",
		`{escape:"He said \"Hello!\""}`,
		`{escape2:'What\'s up?'}`,
		"{novalue:null}",
		`{parent:{child:"hello world"}}`,
		"{boolvalue1:true,boolvalue2:false}",
		` { manyspaces:                               "hello world"  }`,
		"{unterminated",
		"{unterminated2:",
		"{}",
		"{age:30,bmi:-9}",
		`{version:'1.0.0',products:[
		{id:1,name:'4K monitor',price:555},
		{id:20,name:'awesome keyboard',price:90}],currency:'$'}`,
		"{item:[1,2,3]}",
		`{arraymanyspace:[        "one",           "two"
		]}`,
		"{emptyarray:[]}",
		"{emptyarray2:[                  ]}",
		`{root:[[[0,1,2], [{key:"value"}]], ["hey"]]}`,
		"{withoutopen:  ]}",
		"{unterminated3: [}",
		"{unterminated4: [",
	}
	for i, s := range js_obj_strs {
		p := NewParser(s)
		tokens, err := p.Parse()
		if err != nil {
			fmt.Printf("failed to parse item%d: %v\n", i, err)
			continue
		}
		fmt.Printf("%+v\n", tokens)
	}
}
