package parser

import (
	"minisoft-compiler/error"
	"strconv"

	"github.com/antlr4-go/antlr/v4"
)

type LexerErrorListener struct {
	*antlr.DefaultErrorListener
	ErrorCollector *error.ErrorCollector
}

func NewLexerErrorListener(collector *error.ErrorCollector) *LexerErrorListener {
	return &LexerErrorListener{
		ErrorCollector: collector,
	}
}

func (l *LexerErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	// Get the line text for context
	lexer := recognizer.(antlr.Lexer)
	input := lexer.GetInputStream()
	lineText := getLineText(input, line)

	// Check for integer range if the error is about a number
	if msg == "token recognition error" {
		// Try to parse the number
		if num, err := strconv.ParseInt(lineText, 10, 32); err == nil {
			if num < -32768 || num > 32767 {
				msg = "Integer value out of range (-32768 to 32767)"
			} else {
				// If the number is within range, it's not an error
				return
			}
		}
	}

	l.ErrorCollector.AddError(
		error.LexicalError,
		msg,
		line,
		column,
		lineText,
	)
}

type ParserErrorListener struct {
	*antlr.DefaultErrorListener
	ErrorCollector *error.ErrorCollector
}

func NewParserErrorListener(collector *error.ErrorCollector) *ParserErrorListener {
	return &ParserErrorListener{
		ErrorCollector: collector,
	}
}

func (p *ParserErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	// Get the line text for context
	parser := recognizer.(antlr.Parser)
	input := parser.GetInputStream()
	lineText := getLineText(input, line)

	p.ErrorCollector.AddError(
		error.SyntacticalError,
		msg,
		line,
		column,
		lineText,
	)
}

func getLineText(input antlr.IntStream, line int) string {
	// Get the start and end of the line
	start := input.Index()
	input.Seek(0)
	for i := 1; i < line; i++ {
		for input.LA(1) != '\n' && input.LA(1) != antlr.TokenEOF {
			input.Consume()
		}
		if input.LA(1) == '\n' {
			input.Consume()
		}
	}
	start = input.Index()

	// Find the end of the line
	for input.LA(1) != '\n' && input.LA(1) != antlr.TokenEOF {
		input.Consume()
	}
	end := input.Index()

	// Reset the stream position
	input.Seek(start)

	// Extract the line text
	lineText := ""
	for i := start; i < end; i++ {
		lineText += string(rune(input.LA(1)))
		input.Consume()
	}

	// Reset the stream position
	input.Seek(start)
	return lineText
}
