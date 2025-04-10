package parser

import (
	"minisoft-compiler/ast"

	"github.com/antlr4-go/antlr/v4"
)

// Parser represents the Minisoft language parser
type Parser struct {
	visitor *ASTVisitor
}

// NewParser creates a new Parser instance
func NewParser() *Parser {
	return &Parser{
		visitor: NewASTVisitor(),
	}
}

// ParseFile parses a Minisoft source file and returns the AST
func (p *Parser) ParseFile(filename string) (*ast.Program, error) {
	// Create an input stream from the file
	input, err := antlr.NewFileStream(filename)
	if err != nil {
		return nil, err
	}

	// Create a lexer
	lexer := NewMinisoftLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, 0)

	// Create a parser
	parser := NewMinisoftParser(stream)

	// Get the root of the parse tree
	tree := parser.Program()

	// Visit the parse tree and build the AST
	result := p.visitor.Visit(tree)
	if program, ok := result.(*ast.Program); ok {
		return program, nil
	}

	return nil, nil
}
