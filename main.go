package main

import (
	"fmt"
	"os"
	"log"
)

func main() {
	
// Read the file
	code, err := os.ReadFile("program.ms")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	// Convert content to string
	source := string(code)

	lexer := NewLexer(source)

	for {
		token := lexer.NextToken()
		if token.Type == EOF {
			break
		}
		fmt.Printf("%-20s %-10s (Line: %d, Col: %d)\n", token.Type, token.Value, token.Line, token.Col)
	}
}
