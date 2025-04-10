package error

import (
	"fmt"
)

type ErrorType string

const (
	LexicalError     ErrorType = "Lexical Error"
	SyntacticalError ErrorType = "Syntactical Error"
	SemanticError    ErrorType = "Semantic Error"
)

type CompilerError struct {
	Type    ErrorType
	Message string
	Line    int
	Column  int
	Context string
}

func (e *CompilerError) Error() string {
	return fmt.Sprintf("%s at line %d:%d\n  %s\n  %s",
		e.Type, e.Line, e.Column, e.Message, e.Context)
}

type ErrorCollector struct {
	Errors []*CompilerError
}

func NewErrorCollector() *ErrorCollector {
	return &ErrorCollector{
		Errors: make([]*CompilerError, 0),
	}
}

func (ec *ErrorCollector) AddError(errType ErrorType, message string, line, column int, context string) {
	ec.Errors = append(ec.Errors, &CompilerError{
		Type:    errType,
		Message: message,
		Line:    line,
		Column:  column,
		Context: context,
	})
}

func (ec *ErrorCollector) HasErrors() bool {
	return len(ec.Errors) > 0
}

func (ec *ErrorCollector) PrintErrors() {
	for _, err := range ec.Errors {
		fmt.Println(err.Error())
	}
}

func (ec *ErrorCollector) Error() string {
	var result string
	for _, err := range ec.Errors {
		result += err.Error() + "\n"
	}
	return result
}
