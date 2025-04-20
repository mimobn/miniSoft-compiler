package parser

import (
	"fmt"
	"github.com/antlr4-go/antlr/v4"
	"minisoft-compiler/ast"
	"os"
	"strings"
)

type Parser struct{}

func NewParser() *Parser { return &Parser{} }
func (p *Parser) ParseFile(path string) (*ast.Program, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return p.Parse(string(data))
}

type diagnostics struct {
	*antlr.DefaultErrorListener
	messages []string
}

func (d *diagnostics) SyntaxError(_ antlr.Recognizer, _ interface{}, line, col int, msg string, _ antlr.RecognitionException) {
	d.messages = append(d.messages, fmt.Sprintf("%d:%d: %s", line, col+1, msg))
}

type checkedLexer struct {
	antlr.Lexer
	diagnostics *diagnostics
}

func (l *checkedLexer) NextToken() antlr.Token {
	t := l.Lexer.NextToken()
	if t.GetTokenType() == MinisoftLexerID {
		if err := ast.ValidateIdentifier(t.GetText()); err != nil {
			l.diagnostics.SyntaxError(nil, nil, t.GetLine(), t.GetColumn(), err.Error(), nil)
		}
	}
	return t
}
func (p *Parser) Parse(source string) (*ast.Program, error) {
	d := &diagnostics{DefaultErrorListener: antlr.NewDefaultErrorListener()}
	l := NewMinisoftLexer(antlr.NewInputStream(source))
	l.RemoveErrorListeners()
	l.AddErrorListener(d)
	tokens := antlr.NewCommonTokenStream(&checkedLexer{l, d}, 0)
	a := NewMinisoftParser(tokens)
	a.RemoveErrorListeners()
	a.AddErrorListener(d)
	tree := a.Program()
	if len(d.messages) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(d.messages, "\n"))
	}
	v := NewASTVisitor()
	program := v.program(tree)
	if v.err != nil {
		return nil, v.err
	}
	return program, nil
}
