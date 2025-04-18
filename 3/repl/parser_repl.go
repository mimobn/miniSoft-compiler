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

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func (el *ErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	el.Errors = append(el.Errors, fmt.Sprintf("line %d:%d %s", line, column, msg))
}

func truth(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
func evaluateExpression(ctx antlr.ParseTree) (float64, error) {
	if p, ok := ctx.(*parser.PrimaryContext); ok {
		if p.ID() != nil || p.Call() != nil {
			return 0, fmt.Errorf("names require a program declaration")
		}
		if p.Expression() != nil {
			v, err := evaluateExpression(p.Expression())
			if p.NOT() != nil {
				v = truth(v == 0)
			}
			return v, err
		}
		return strconv.ParseFloat(strings.Join(strings.Fields(strings.Trim(p.GetText(), "()")), ""), 64)
	}
	left, err := evaluateExpression(ctx.GetChild(0).(antlr.ParseTree))
	if err != nil {
		return 0, err
	}
	for i := 1; i < ctx.GetChildCount(); i += 2 {
		op := ctx.GetChild(i).(antlr.TerminalNode).GetText()
		if op == "AND" && left == 0 {
			continue
		}
		if op == "OR" && left != 0 {
			left = 1
			continue
		}
		right, err := evaluateExpression(ctx.GetChild(i + 1).(antlr.ParseTree))
		if err != nil {
			return 0, err
		}
		switch op {
		case "+":
			left += right
		case "-":
			left -= right
		case "*":
			left *= right
		case "/":
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		case "<":
			left = truth(left < right)
		case ">":
			left = truth(left > right)
		case "<=":
			left = truth(left <= right)
		case ">=":
			left = truth(left >= right)
		case "==":
			left = truth(left == right)
		case "!=":
			left = truth(left != right)
		case "AND", "OR":
			left = truth(right != 0)
		}
	}
	return left, nil
}

func StartParserREPL(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	user, err := user.Current()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Hello %s! This is the MiniSoft programming language!\n",
		user.Username)
	fmt.Printf(MINI_SOFT)
	fmt.Printf("\n Write Any expretion !!\n")
	fmt.Fprintf(out, "Minisoft Parser REPL\n")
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

		// Create input stream from the line
		input := antlr.NewInputStream(line)
		lexer := parser.NewMinisoftLexer(input)
		stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)

		// Create parser with error listener
		p := parser.NewMinisoftParser(stream)
		errorListener := &ErrorListener{DefaultErrorListener: antlr.NewDefaultErrorListener()}
		lexer.RemoveErrorListeners()
		lexer.AddErrorListener(errorListener)
		p.RemoveErrorListeners()
		p.AddErrorListener(errorListener)

		// Try to parse the expression
		tree := p.Expression()
		if stream.LA(1) != antlr.TokenEOF {
			errorListener.Errors = append(errorListener.Errors, "unexpected trailing input")
		}

		// Print errors if any
		if len(errorListener.Errors) > 0 {
			fmt.Fprintf(out, "Errors:\n")
			for _, err := range errorListener.Errors {
				fmt.Fprintf(out, "  %s\n", err)
			}
		} else {
			fmt.Fprintf(out, "Valid expression\n")
			fmt.Fprintf(out, "Parse tree: %s\n", tree.ToStringTree(nil, p))

			// Evaluate the expression
			result, err := evaluateExpression(tree)
			if err != nil {
				fmt.Fprintf(out, "Evaluation error: %v\n", err)
			} else {
				fmt.Fprintf(out, "Expected value: %v\n", result)
			}
		}
		fmt.Fprintf(out, "\n")
	}
}
