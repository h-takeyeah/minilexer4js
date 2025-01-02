//go:build ignore

package main

import (
	"fmt"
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

	switch p.text[p.pos] {
	case '{':
		return p.parseObject()
	case '\'':
	case '"':
		return p.parseString()
	default:
		return p.parseIdentifier()
	}

	return nil, nil
}

func (p *Parser) parseObject() (map[string]interface{}, error) {
	result := make(map[string]interface{})
	p.pos++ // skip '{'

	for {
		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Unterminated object at position %d", p.pos)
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
			return nil, err
		}
		result[key] = value
		p.skipWhitespace()
		if p.pos >= p.length {
			return nil, fmt.Errorf("Unterminated object at position %d", p.pos)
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

func main() {
	js_obj_strs := []string{
		"{key1:\"hello world\"}",
		"{parent:{child:\"hello world\"}}",
		" { manyspaces:                               \"hello world\"  }",
		"{unterminated",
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
