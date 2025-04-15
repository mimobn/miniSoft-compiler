package token

import (
	"strings"
	"unicode"
)

type TokenType string

const (
	STRING  = "STRING"
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT        = "IDENT"        // add, foobar, x, y, ...
	INT          = "INT"          // < 32767
	PSIGNEDINT   = "PSIGNEDINT"   // (+1)
	NSIGNEDINT   = "NSIGNEDINT"   // (-1) > -32768
	FLOAT        = "FLOAT"        // 1.23
	PSIGNEDFLOAT = "PSIGNEDFLOAT" // (+1.2)
	NSIGNEDFLOAT = "NSIGNEDFLOAT" // (-1.2)

	// Operators
	DEFINE   = ":"
	ASSIGN   = ":="
	PLUS     = "+"
	MINUS    = "-"
	BANG     = "!"
	ASTERISK = "*"
	SLASH    = "/"
	AND      = "AND"
	OR       = "OR"

	LT  = "<"
	LTE = "<="
	GT  = ">"
	GTE = ">="

	EQ     = "=="
	NOT_EQ = "!="

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	PERIOD    = "."

	LPAREN   = "("
	RPAREN   = ")"
	LBRACE   = "{"
	RBRACE   = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Keywords
	MAINPRGM = "MAINPRGM"

	FUNCTION  = "FUNCTION"
	LET       = "LET"
	VAR       = "VAR"
	INTTYPE   = "INTTYPE"
	FLOATTYPE = "FLOATYPE"
	CONST     = "CONST"
	BEGIN     = "BEGIN"
	DEFINE_W  = "DEFINE_W"
	TRUE      = "TRUE"
	FALSE     = "FALSE"
	IF        = "IF"
	THEN      = "THEN"
	ELSE      = "ELSE"
	RETURN    = "RETURN"
	DO        = "DO"
	WHILE     = "WHILE"
	FOR       = "FOR"
	FROM      = "FROM"
	TO        = "TO"
	STEP      = "STEP"
	INPUT     = "INPUT"
	OUTPUT    = "OUTPUT"
	END       = "END"
)

type Token struct {
	Type    TokenType
	Literal string
}

var keywords = map[string]TokenType{
	"fn":     FUNCTION,
	"let":    LET,
	"true":   TRUE,
	"false":  FALSE,
	"if":     IF,
	"else":   ELSE,
	"return": RETURN,
	"Int":    INTTYPE,
	"Float":  FLOATTYPE,
	"AND":    AND,
	"OR":     OR,

	"MainPrgm": MAINPRGM,
	"Var":      VAR,
	"@define":  DEFINE_W,
	"Const":    CONST,
	"BeginPg":  BEGIN,
	"EndPg":    END,
	"then":     THEN,
	"do":       DO,
	"while":    WHILE,
	"for":      FOR,
	"from":     FROM,
	"to":       TO,
	"step":     STEP,
	"input":    INPUT,
	"output":   OUTPUT,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	if len(ident) > 14 || ident[len(ident)-1] == '_' || strings.Contains(ident, "__") || containsUppercaseAfterFirst(ident) {
		return ILLEGAL
	}
	return IDENT
}

func containsUppercaseAfterFirst(s string) bool {
	if len(s) < 2 {
		return false
	}
	return strings.IndexFunc(s[1:], unicode.IsUpper) != -1
}
