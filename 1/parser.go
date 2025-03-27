package main

import (
	"fmt"
	
)

// Parser struct
type Parser struct {
	lexer  *Lexer
	tokens []Token
	pos    int
}

// NewParser creates a new parser
func NewParser(lex *Lexer) *Parser {
	// Collect all tokens from the lexer
	tokens := []Token{}
	for tok := lex.NextToken(); tok.Type != EOF; tok = lex.NextToken() {
		tokens = append(tokens, tok)
	}

	return &Parser{lexer: lex, tokens: tokens, pos: 0}
}

// Peek returns the current token
func (p *Parser) Peek() Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return Token{Type: EOF, Value: ""}
}

// Advance moves to the next token
func (p *Parser) Advance() Token {
	tok := p.Peek()
	p.pos++
	return tok
}

// ParseProgram starts parsing the program
func (p *Parser) ParseProgram() {
	fmt.Println("Parsing program...")

	// Example: Checking if the program starts with "MainPrgm"
	tok := p.Advance()
	if tok.Type != KEYWORD_MAIN || tok.Value != "MainPrgm"{
		fmt.Println("Error: Program must start with 'MainPrgm'")
		fmt.Println(tok.Value,tok.Type)
		return
	}

	// Consume the program name
	tok = p.Advance()
	if tok.Type != IDENTIFIER{
		fmt.Println("Error: Expected program name after 'MainPrgm'")
		return
	}

	fmt.Println("Successfully parsed program:", tok.Value)
}
