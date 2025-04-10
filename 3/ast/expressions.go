package ast

// BinaryExpression represents a binary operation
type BinaryExpression struct {
	Left     Expression
	Operator string
	Right    Expression
}

func (e *BinaryExpression) expressionNode()      {}
func (e *BinaryExpression) TokenLiteral() string { return e.Operator }

// UnaryExpression represents a unary operation
type UnaryExpression struct {
	Operator string
	Operand  Expression
}

func (e *UnaryExpression) expressionNode()      {}
func (e *UnaryExpression) TokenLiteral() string { return e.Operator }

// IdentifierExpression represents a variable reference
type IdentifierExpression struct {
	Name  string
	Index Expression // nil for simple variables, non-nil for array elements
}

func (e *IdentifierExpression) expressionNode()      {}
func (e *IdentifierExpression) TokenLiteral() string { return e.Name }

// IntegerLiteral represents an integer constant
type IntegerLiteral struct {
	Value int64
}

func (e *IntegerLiteral) expressionNode()      {}
func (e *IntegerLiteral) TokenLiteral() string { return "INT" }

// FloatLiteral represents a floating-point constant
type FloatLiteral struct {
	Value float64
}

func (e *FloatLiteral) expressionNode()      {}
func (e *FloatLiteral) TokenLiteral() string { return "FLOAT" }

// StringLiteral represents a string constant
type StringLiteral struct {
	Value string
}

func (e *StringLiteral) expressionNode()      {}
func (e *StringLiteral) TokenLiteral() string { return "STRING" }
