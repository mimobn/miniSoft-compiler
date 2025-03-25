package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Token represents a single token in the source code
type Token struct {
	Type  string
	Value string
}

// Token definitions
var tokenPatterns = map[string]string{
	"PRINT":     `print`,
	"NUMBER":    `\d+`,
	"IDENT":     `[a-zA-Z_][a-zA-Z0-9_]*`,
	"ASSIGN":    `=`,
	"PLUS":      `\+`,
	"MINUS":     `-`,
	"LPAREN":    `\(`,
	"RPAREN":    `\)`,
	"SEMICOLON": `;`,
}

// Tokenize function - converts input code into tokens
func tokenize(input string) []Token {
	var tokens []Token
	for input != "" {
		matched := false
		for tokenType, pattern := range tokenPatterns {
			re := regexp.MustCompile(`^\s*(` + pattern + `)`)
			if match := re.FindString(input); match != "" {
				tokens = append(tokens, Token{Type: tokenType, Value: match})
				input = strings.TrimPrefix(input, match)
				matched = true
				break
			}
		}
		if !matched {
			fmt.Println("Unexpected token:", input)
			break
		}
	}
	return tokens
}
