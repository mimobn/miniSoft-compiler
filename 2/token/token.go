package token

type TokenType string

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"   // < 32767
	PSIGNEDINT = "PSIGNEDINT" // (+1)
	NSIGNEDINT = "NSIGNEDINT" // (-1) > -32768
	FLOAT = "FLOAT" // 1.23
	PSIGNEDFLOAT = "PSIGNEDFLOAT" // (+1.2)
	NSIGNEDFLOAT = "NSIGNEDFLOAT" // (-1.2)

	// Operators
	DEFINE 	 = ":"
	ASSIGN   = ":="
	PLUS     = "+"
	MINUS    = "-"
	BANG     = "!"
	ASTERISK = "*"
	SLASH    = "/"
	AND 	 = "AND"
	OR 		 = "OR"

	LT = "<"
	LTE= "<="
	GT = ">"
	GTE= ">="

	EQ     = "=="
	NOT_EQ = "!="

	// Delimiters
	COMMA     = ","
	SEMICOLON = ";"
	PERIOD 	  = "."

	LPAREN = "("
	RPAREN = ")"
	LBRACE = "{"
	RBRACE = "}"
	LBRACKET = "["
	RBRACKET = "]"

	// Keywords
	MAINPRGM = "MAINPRGM"
	
	FUNCTION = "FUNCTION"
	LET      = "LET"
	VAR		 = "VAR"
	INTTYPE 	 = "INT"
	FLOATTYPE 	 = "FLOAT"
	CONST  	 = "CONST"
	BEGIN    = "BEGIN"
	DEFINE_W = "DEFINE_W"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	IF       = "IF"
	THEN 	 = "THEN"
	ELSE     = "ELSE"
	RETURN   = "RETURN"
	DO		 = "DO"
	WHILE 	 = "WHILE"
	FOR		 = "FOR"
	FROM 	 = "FROM"
	TO 		 = "TO"
	STEP     = "STEP"
	INPUT	 = "INPUT"
	OUTPUT   = "OUTPUT"
	END 	 = "END"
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
	"Int": INTTYPE,
	"Float": FLOATTYPE,

	"MainPrgm": MAINPRGM,
	"Var":		 VAR,	
	"@define": DEFINE_W,
	"Const":   CONST,
	"BginPg":  BEGIN,
	"EndPg":   END,
	"Then":    THEN,
	"Do": 	   DO,
	"While":   WHILE,
	"For":	   FOR,
	"From":	   FROM,
	"To":	   TO,
	"Step":	   STEP,
	"Input":   INPUT,
	"Output":  OUTPUT,
	
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
