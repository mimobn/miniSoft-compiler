package ast

type Position struct{ Line, Column int }
type Binding struct{ Name, Type string }
type Declaration struct {
	Binding
	Position
	Size     int
	Constant Expression
	Function *Function
}
type Function struct {
	Parameters []Binding
	Result     Expression
}
type Call struct {
	Name      string
	Arguments []Expression
}

func (*Call) expressionNode()        {}
func (c *Call) TokenLiteral() string { return c.Name }
