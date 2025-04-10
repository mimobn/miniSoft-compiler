package repl

import (
	"bufio"
	"fmt"
	"io"
	"minisoft-compiler/parser"
	"os/user"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

const MINI_SOFT = `    __  ____       _ _____       ______ 
   /  |/  (_)___  (_) ___/____  / __/ /_
  / /|_/ / / __ \/ /\__ \/ __ \/ /_/ __/
 / /  / / / / / / /___/ / /_/ / __/ /_  
/_/  /_/_/_/ /_/_//____/\____/_/  \__/
 `

func StartLexerREPL(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	user, err := user.Current()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Hello %s! This is the MiniSoft programming language!\n",
		user.Username)
	fmt.Printf(MINI_SOFT)
	fmt.Printf("\nFeel free to type in any lexical entities\n")
	fmt.Fprintf(out, "Minisoft Lexer REPL\n")
	fmt.Fprintf(out, "Type 'exit' to quit\n\n")

	for {
		fmt.Fprintf(out, ">> ")
		if !scanner.Scan() {
			return
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "exit" {
			return
		}

		// Print all tokens
		fmt.Fprintf(out, "Tokens:\n")

		// Create input stream from the line
		input := antlr.NewInputStream(line)
		lexer := parser.NewMinisoftLexer(input)
		tokens := lexer.GetAllTokens()

		for _, token := range tokens {
			tokenName := lexer.SymbolicNames[token.GetTokenType()]
			if tokenName == "ID" {
				if len(token.GetText()) > 14 {
					fmt.Fprintf(out, "  UNKOWN: '%s' , size must be above 14\n", token.GetText())
				} else {
					fmt.Fprintf(out, "  %s: '%s'\n", tokenName, token.GetText())
				}
			} else if tokenName == "ENTIER" {
				val, err := strconv.Atoi(token.GetText())
				if err == nil {
					if val > 32767 {
						fmt.Fprintf(out, "  UNKOWN: '%s' , INT must be below 32768\n", token.GetText())
					} else {
					fmt.Fprintf(out, "  %s: '%s'\n", tokenName, token.GetText())
					}
				}
			} else if tokenName == "ENTIER_S" {
				tokenText := token.GetText()
				cleaned := strings.Trim(tokenText, "()")
				val, err := strconv.Atoi(cleaned)
				if err == nil {
					if val > 32767 && val < -32768 {
						fmt.Fprintf(out, "  UNKOWN: '%s' , INT must be in range (-32768) and (+32767)\n", token.GetText())
					} else {
						fmt.Fprintf(out, "  %s: '%s'\n", tokenName, token.GetText())
					}
				}
			} else {
				fmt.Fprintf(out, "  %s: '%s'\n", tokenName, token.GetText())
			}

		}
		fmt.Fprintf(out, "\n")
	}
}
