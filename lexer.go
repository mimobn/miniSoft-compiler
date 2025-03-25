package main

import (
	"strings"
	"unicode"
)

// TokenType represents different types of tokens
type TokenType string

const (
	EOF            TokenType = "EOF"
	IDENTIFIER     TokenType = "IDENTIFIER"
	KEYWORD_MAIN   TokenType = "MainPrgm"
	KEYWORD_VAR    TokenType = "VAR"
	KEYWORD_LET    TokenType = "LET"
	KEYWORD_DEFINE TokenType = "DEFINE"
	KEYWORD_BEGIN  TokenType = "BEGINPG"
	KEYWORD_END    TokenType = "ENDPG"
	KEYWORD_IF     TokenType = "IF"
	KEYWORD_ELSE   TokenType = "ELSE"
	KEYWORD_DO     TokenType = "DO"
	KEYWORD_WHILE  TokenType = "WHILE"
	KEYWORD_FOR    TokenType = "FOR"
	KEYWORD_INPUT  TokenType = "INPUT"
	KEYWORD_OUTPUT TokenType = "OUTPUT"
	INT_LITERAL    TokenType = "INT_LITERAL"
	FLOAT_LITERAL  TokenType = "FLOAT_LITERAL"
	ASSIGN         TokenType = "ASSIGN"
	SEMICOLON      TokenType = "SEMICOLON"
	COMMA          TokenType = "COMMA"
	COLON          TokenType = "COLON"
	LEFT_BRACE     TokenType = "LEFT_BRACE"
	RIGHT_BRACE    TokenType = "RIGHT_BRACE"
	LEFT_BRACKET   TokenType = "LEFT_BRACKET"
	RIGHT_BRACKET  TokenType = "RIGHT_BRACKET"
	COMMENT        TokenType = "COMMENT"
	OPERATOR       TokenType = "OPERATOR"
)

// Token structure
type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}

// Lexer struct
type Lexer struct {
	input  string
	pos    int
	line   int
	col    int
	length int
}

// NewLexer initializes a lexer
func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0, line: 1, col: 1, length: len(input)}
}

// NextToken scans and returns the next token
func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= l.length {
		return Token{Type: EOF, Value: "", Line: l.line, Col: l.col}
	}

	ch := l.input[l.pos]

	// Identifiers & Keywords
	if unicode.IsLetter(rune(ch)) {
		startPos := l.pos
		for l.pos < l.length && (unicode.IsLetter(rune(l.input[l.pos])) || unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '_') {
			l.pos++
			l.col++
		}
		word := l.input[startPos:l.pos]
		return Token{Type: l.lookupKeyword(word), Value: word, Line: l.line, Col: l.col}
	}

	// Numbers (Int & Float)
	if unicode.IsDigit(rune(ch)) {
		startPos := l.pos
		isFloat := false
		for l.pos < l.length && (unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '.') {
			if l.input[l.pos] == '.' {
				if isFloat {
					break // Only one dot allowed
				}
				isFloat = true
			}
			l.pos++
			l.col++
		}
		num := l.input[startPos:l.pos]
		tokenType := INT_LITERAL
		if isFloat {
			tokenType = FLOAT_LITERAL
		}
		return Token{Type: tokenType, Value: num, Line: l.line, Col: l.col}
	}

	// Comments
	if strings.HasPrefix(l.input[l.pos:], "< !-") {
		startPos := l.pos
		l.pos += 3
		for l.pos+3 < l.length && l.input[l.pos:l.pos+3] != "-!>" {
			l.pos++
			l.col++
		}
		if l.pos+3 < l.length {
			l.pos += 3 // Consume '-!>'
		}
		return Token{Type: COMMENT, Value: l.input[startPos:l.pos], Line: l.line, Col: l.col}
	}
	if strings.HasPrefix(l.input[l.pos:], "{--") {
		startPos := l.pos
		l.pos += 3
		for l.pos+3 < l.length && l.input[l.pos:l.pos+3] != "--}" {
			l.pos++
			l.col++
		}
		if l.pos+3 < l.length {
			l.pos += 3 // Consume '--}'
		}
		return Token{Type: COMMENT, Value: l.input[startPos:l.pos], Line: l.line, Col: l.col}
	}

	// Operators & Symbols
	switch ch {
	case ':':
		l.pos++
		l.col++
		if l.pos < l.length && l.input[l.pos] == '=' {
			l.pos++
			l.col++
			return Token{Type: ASSIGN, Value: ":=", Line: l.line, Col: l.col}
		}
		return Token{Type: COLON, Value: ":", Line: l.line, Col: l.col}
	case ';':
		l.pos++
		l.col++
		return Token{Type: SEMICOLON, Value: ";", Line: l.line, Col: l.col}
	case ',':
		l.pos++
		l.col++
		return Token{Type: COMMA, Value: ",", Line: l.line, Col: l.col}
	case '{':
		l.pos++
		l.col++
		return Token{Type: LEFT_BRACE, Value: "{", Line: l.line, Col: l.col}
	case '}':
		l.pos++
		l.col++
		return Token{Type: RIGHT_BRACE, Value: "}", Line: l.line, Col: l.col}
	case '[':
		l.pos++
		l.col++
		return Token{Type: LEFT_BRACKET, Value: "[", Line: l.line, Col: l.col}
	case ']':
		l.pos++
		l.col++
		return Token{Type: RIGHT_BRACKET, Value: "]", Line: l.line, Col: l.col}
	case '+', '-', '*', '/', '>', '<', '=', '!':
		startPos := l.pos
		l.pos++
		l.col++
		return Token{Type: OPERATOR, Value: l.input[startPos:l.pos], Line: l.line, Col: l.col}
	}

	// Unknown character
	l.pos++
	l.col++
	return Token{Type: "UNKNOWN", Value: string(ch), Line: l.line, Col: l.col}
}

// Skip whitespace
func (l *Lexer) skipWhitespace() {
	for l.pos < l.length {
		ch := l.input[l.pos]
		if ch == '\n' {
			l.line++
			l.col = 1
		} else if unicode.IsSpace(rune(ch)) {
			l.col++
		} else {
			break
		}
		l.pos++
	}
}

// Lookup keyword
func (l *Lexer) lookupKeyword(word string) TokenType {
	keywords := map[string]TokenType{
		"MainPrgm": KEYWORD_MAIN,
		"Var":      KEYWORD_VAR,
		"let":      KEYWORD_LET,
		"@define":  KEYWORD_DEFINE,
		"BeginPg":  KEYWORD_BEGIN,
		"EndPg":    KEYWORD_END,
		"if":       KEYWORD_IF,
		"else":     KEYWORD_ELSE,
		"do":       KEYWORD_DO,
		"while":    KEYWORD_WHILE,
		"for":      KEYWORD_FOR,
		"input":    KEYWORD_INPUT,
		"output":   KEYWORD_OUTPUT,
	}

	if tokType, exists := keywords[word]; exists {
		return tokType
	}
	return IDENTIFIER
}
