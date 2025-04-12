package ast

// AssignmentStatement represents an assignment statement
type AssignmentStatement struct {
	Target string
	Index  Expression // nil for simple assignments, non-nil for array assignments
	Value  Expression
}

func (s *AssignmentStatement) statementNode()       {}
func (s *AssignmentStatement) TokenLiteral() string { return ":=" }

// IfStatement represents an if statement
type IfStatement struct {
	Condition Expression
	ThenBody  []Statement
	ElseBody  []Statement // nil if no else block
}

func (s *IfStatement) statementNode()       {}
func (s *IfStatement) TokenLiteral() string { return "if" }

// WhileStatement represents a while statement
type WhileStatement struct {
	Condition Expression
	Body      []Statement
}

func (s *WhileStatement) statementNode()       {}
func (s *WhileStatement) TokenLiteral() string { return "while" }

// ForStatement represents a for statement
type ForStatement struct {
	Variable string
	From     Expression
	To       Expression
	Step     Expression // nil if no step specified
	Body     []Statement
}

func (s *ForStatement) statementNode()       {}
func (s *ForStatement) TokenLiteral() string { return "for" }

// InputStatement represents an input statement
type InputStatement struct {
	Target string
	Index  Expression // nil for simple variables, non-nil for array elements
}

func (s *InputStatement) statementNode()       {}
func (s *InputStatement) TokenLiteral() string { return "input" }

// OutputStatement represents an output statement
type OutputStatement struct {
	Values     []Expression
	Message    string // empty if no message
	Expression Expression
}

func (s *OutputStatement) statementNode()       {}
func (s *OutputStatement) TokenLiteral() string { return "output" }
