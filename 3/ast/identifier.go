package ast

import "fmt"

// Identifier represents an identifier in the AST
type Identifier struct {
	Token string // The actual token
	Value string // The value of the identifier
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token }

// NewIdentifier creates a new Identifier node
func NewIdentifier(token, value string) *Identifier {
	return &Identifier{
		Token: token,
		Value: value,
	}
}

// ValidateIdentifier validates an identifier according to Minisoft rules
func ValidateIdentifier(id string) error {
	// Check length
	if len(id) > 14 {
		return fmt.Errorf("identifier '%s' exceeds maximum length of 14 characters", id)
	}

	// Check if it starts with a letter
	if len(id) == 0 || !isLetter(rune(id[0])) {
		return fmt.Errorf("identifier '%s' must start with a letter", id)
	}

	// Check for uppercase characters after first position
	if len(id) > 1 {
		for i := 1; i < len(id); i++ {
			if isUpperCase(rune(id[i])) {
				return fmt.Errorf("identifier '%s' contains uppercase characters after the first position", id)
			}
		}
	}

	// Check for underscore at the end
	if id[len(id)-1] == '_' {
		return fmt.Errorf("identifier '%s' cannot end with an underscore", id)
	}

	// Check for two successive underscores
	for i := 0; i < len(id)-1; i++ {
		if id[i] == '_' && id[i+1] == '_' {
			return fmt.Errorf("identifier '%s' cannot contain two successive underscores", id)
		}
	}

	return nil
}

// Helper functions
func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isUpperCase(r rune) bool {
	return r >= 'A' && r <= 'Z'
}
