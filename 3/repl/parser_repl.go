package repl

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"os/user"
	"minisoft-compiler/parser"

	"github.com/antlr4-go/antlr/v4"
)

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors []string
}

func (el *ErrorListener) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	el.Errors = append(el.Errors, fmt.Sprintf("line %d:%d %s", line, column, msg))
}

func toBool(val interface{}) bool {
	switch v := val.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	default:
		return false
	}
}
func toFloat(val interface{}) float64 {
	switch v := val.(type) {
	case bool:
		if v {
			return 1.0
		}
		return 0.0
	case float64:
		return v
	default:
		panic("unsupported type in toFloat")
	}
}

func evaluateExpression(ctx antlr.ParseTree) (interface{}, error) {
	switch t := ctx.(type) {
	case *parser.ExpressionContext:
		return evaluateExpression(t.LogicalOr())

	case *parser.LogicalOrContext:
		left, err := evaluateExpression(t.LogicalAnd(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllLogicalAnd()) > 1 {
			right, err := evaluateExpression(t.LogicalAnd(1))
			if err != nil {
				return nil, err
			}
			result := toBool(left) || toBool(right)
			if result {
				return 1.0, nil
			}
			return 0.0, nil
		}
		return left, nil

	case *parser.LogicalAndContext:
		left, err := evaluateExpression(t.Equality(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllEquality()) > 1 {
			right, err := evaluateExpression(t.Equality(1))
			if err != nil {
				return nil, err
			}
			result := toBool(left) && toBool(right)
			if result {
				return 1.0, nil
			}
			return 0.0, nil
		}
		return left, nil

	case *parser.EqualityContext:
		left, err := evaluateExpression(t.Comparison(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllComparison()) > 1 {
			right, err := evaluateExpression(t.Comparison(1))
			if err != nil {
				return nil, err
			}
			op := t.GetChild(1).(antlr.TerminalNode).GetText()
			switch op {
			case "==":
				if left == right {
					return 1.0, nil
				}
				return 0.0, nil
			case "!=":
				if left != right {
					return 1.0, nil
				}
				return 0.0, nil
			}
		}
		return left, nil

	case *parser.ComparisonContext:
		left, err := evaluateExpression(t.Terme(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllTerme()) > 1 {
			right, err := evaluateExpression(t.Terme(1))
			if err != nil {
				return nil, err
			}
			op := t.GetChild(1).(antlr.TerminalNode).GetText()
			l := left.(float64)
			r := right.(float64)
			switch op {
			case "<":
				if l < r {
					return 1.0, nil
				}
				return 0.0, nil
			case ">":
				if l > r {
					return 1.0, nil
				}
				return 0.0, nil
			case "<=":
				if l <= r {
					return 1.0, nil
				}
				return 0.0, nil
			case ">=":
				if l >= r {
					return 1.0, nil
				}
				return 0.0, nil
			}
		}
		return left, nil

	case *parser.TermeContext:
		left, err := evaluateExpression(t.Facteur(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllFacteur()) > 1 {
			right, err := evaluateExpression(t.Facteur(1))
			if err != nil {
				return nil, err
			}
			right = toFloat(right)
			left = toFloat(left)
			op := t.GetChild(1).(antlr.TerminalNode).GetText()
			switch op {
			case "+":
				return left.(float64) + right.(float64), nil
			case "-":
				return left.(float64) - right.(float64), nil
			}
		}
		return left, nil

	case *parser.FacteurContext:
		left, err := evaluateExpression(t.Primary(0))
		if err != nil {
			return nil, err
		}
		if len(t.AllPrimary()) > 1 {
			right, err := evaluateExpression(t.Primary(1))
			if err != nil {
				return nil, err
			}
			op := t.GetChild(1).(antlr.TerminalNode).GetText()
			switch op {
			case "*":
				return left.(float64) * right.(float64), nil
			case "/":
				return left.(float64) / right.(float64), nil
			}
		}
		return left, nil

	case *parser.PrimaryContext:
		if t.ENTIER() != nil {
			val, _ := strconv.ParseFloat(t.ENTIER().GetText(), 64)
			return val, nil
		}
		if t.REEL() != nil {
			val, _ := strconv.ParseFloat(t.REEL().GetText(), 64)
			return val, nil
		}
		if t.ENTIER_S() != nil {
			text := t.ENTIER_S().GetText()
			text = strings.Trim(text, "()")
			val, _ := strconv.ParseFloat(text, 64)
			return val, nil
		}
		if t.REEL_S() != nil {
			text := t.REEL_S().GetText()
			text = strings.Trim(text, "()")
			val, _ := strconv.ParseFloat(text, 64)
			return val, nil
		}
		if t.LPAREN() != nil {
			return evaluateExpression(t.Expression())
		}
		if t.NOT() != nil {
			val, err := evaluateExpression(t.Expression())
			if err != nil {
				return nil, err
			}
			result := !toBool(val)
			if result {
				return 1.0, nil
			}
			return 0.0, nil
		}
	}

	return nil, fmt.Errorf("unsupported expression type")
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
		errorListener := &ErrorListener{}
		p.RemoveErrorListeners()
		p.AddErrorListener(errorListener)

		// Try to parse the expression
		tree := p.Expression()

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
