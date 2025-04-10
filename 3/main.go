package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"minisoft-compiler/parser"
	"minisoft-compiler/repl"
)

func main() {
	// Parse command line flags
	replMode := flag.String("repl", "", "REPL mode: 'lexer' or 'parser'")
	flag.Parse()

	// Handle REPL mode
	if *replMode != "" {
		switch strings.ToLower(*replMode) {
		case "lexer":
			repl.StartLexerREPL(os.Stdin, os.Stdout)
		case "parser":
			repl.StartParserREPL(os.Stdin, os.Stdout)
		default:
			fmt.Println("Invalid REPL mode. Use: -repl lexer' or 'parser'")
			os.Exit(1)
		}
		return
	}

	// Check if a file was provided
	if len(flag.Args()) == 0 {
		fmt.Println("Please provide a Minisoft source file")
		os.Exit(1)
	}

	// Create parser and parse the file
	p := parser.NewParser()
	program, err := p.ParseFile(flag.Args()[0])
	if err != nil {
		fmt.Printf("Error parsing file: %v\n", err)
		os.Exit(1)
	}

	if program == nil || len(program.Statements) == 0 {
		fmt.Println("Compilation failed: No valid program statements found")
		os.Exit(1)
	}

	fmt.Println("Compilation successful!")
	fmt.Printf("Parsed program: %+v\n", program)
}
