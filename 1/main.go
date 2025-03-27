package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	// Read the file
	code, err := os.ReadFile("program.ms")
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	// Convert content to string
	source := string(code)

	// Create a new lexer instance
	lex := NewLexer(source)

	// Create a new parser instance
	par := NewParser(lex)

	// Start parsing
	par.ParseProgram()
	fmt.Println("Parsing completed.")
}
