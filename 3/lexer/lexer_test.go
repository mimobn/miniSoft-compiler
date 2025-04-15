package lexer

import (
	"testing"

	"minisoft-compiler/token"
)

func TestNextToken(t *testing.T) {
	input := `
	let add = fn(x, y) {
  x + y;
};
MainPrgm L3_software ;
Var

let five: Int;
let ten, result: Int;
let A,B: [Int; 10] ;
let abcdfafkdssfdaffs: Int;
let ab_:Int;
let a__b: Float;
@define Const Software : Int = 91;
BeginPg
{
result := add(five,ten);
B[5] := (five +2) / (5-ten +(-3));
if (5 < 10) then{
	return true;
} else {
	return false;
}
do {
x:= x+1;
} while (x<100 AND x <200 OR x!=0);
for i from 1 to 10 step 2 {
	x++;
}
input(x);
output("vous avez", x);
<!- single line comment   -!>
{-- 
	multi
	line 
	comment
--}
}
EndPg ;	

`

	tests := []struct {
		expectedType    token.TokenType
		expectedLiteral string
	}{
		{token.LET, "let"},
		{token.IDENT, "add"},
		{token.ASSIGN, "="},
		{token.FUNCTION, "fn"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.COMMA, ","},
		{token.IDENT, "y"},
		{token.RPAREN, ")"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.IDENT, "y"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.SEMICOLON, ";"},
		{token.MAINPRGM, "MainPrgm"},
		{token.IDENT, "L3_software"},
		{token.SEMICOLON, ";"},
		{token.VAR, "Var"},
		{token.LET, "let"},
		{token.IDENT, "five"},
		{token.DEFINE, ":"},
		{token.INTTYPE, "Int"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.IDENT, "ten"},
		{token.COMMA, ","},
		{token.IDENT, "result"},
		{token.DEFINE, ":"},
		{token.INTTYPE, "Int"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.IDENT, "A"},
		{token.COMMA, ","},
		{token.IDENT, "B"},
		{token.DEFINE, ":"},
		{token.LBRACKET, "["},
		{token.INTTYPE, "Int"},
		{token.SEMICOLON, ";"},
		{token.INT, "10"},
		{token.RBRACKET, "]"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.ILLEGAL, "abcdfafkdssfdaffs"},
		{token.DEFINE, ":"},
		{token.INTTYPE, "Int"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.ILLEGAL, "ab_"},
		{token.DEFINE, ":"},
		{token.INTTYPE, "Int"},
		{token.SEMICOLON, ";"},
		{token.LET, "let"},
		{token.ILLEGAL, "a__b"},
		{token.DEFINE, ":"},
		{token.FLOATTYPE, "Float"},
		{token.SEMICOLON, ";"},
		{token.DEFINE_W, "@define"},
		{token.CONST, "Const"},
		{token.IDENT, "Software"},
		{token.DEFINE, ":"},
		{token.INTTYPE, "Int"},
		{token.ASSIGN, "="},
		{token.INT, "91"},
		{token.SEMICOLON, ";"},
		{token.BEGIN, "BeginPg"},
		{token.LBRACE, "{"},
		{token.IDENT, "result"},
		{token.ASSIGN, ":="},
		{token.IDENT, "add"},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.COMMA, ","},
		{token.IDENT, "ten"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.IDENT, "B"},
		{token.LBRACKET, "["},
		{token.INT, "5"},
		{token.RBRACKET, "]"},
		{token.ASSIGN, ":="},
		{token.LPAREN, "("},
		{token.IDENT, "five"},
		{token.PLUS, "+"},
		{token.INT, "2"},
		{token.RPAREN, ")"},
		{token.SLASH, "/"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.MINUS, "-"},
		{token.IDENT, "ten"},
		{token.PLUS, "+"},
		{token.NSIGNEDINT, "(-3)"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.IF, "if"},
		{token.LPAREN, "("},
		{token.INT, "5"},
		{token.LT, "<"},
		{token.INT, "10"},
		{token.RPAREN, ")"},
		{token.THEN, "then"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.TRUE, "true"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.ELSE, "else"},
		{token.LBRACE, "{"},
		{token.RETURN, "return"},
		{token.FALSE, "false"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.DO, "do"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.ASSIGN, ":="},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.INT, "1"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.WHILE, "while"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.LT, "<"},
		{token.INT, "100"},
		{token.AND, "AND"},
		{token.IDENT, "x"},
		{token.LT, "<"},
		{token.INT, "200"},
		{token.OR, "OR"},
		{token.IDENT, "x"},
		{token.NOT_EQ, "!="},
		{token.INT, "0"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.FOR, "for"},
		{token.IDENT, "i"},
		{token.FROM, "from"},
		{token.INT, "1"},
		{token.TO, "to"},
		{token.INT, "10"},
		{token.STEP, "step"},
		{token.INT, "2"},
		{token.LBRACE, "{"},
		{token.IDENT, "x"},
		{token.PLUS, "+"},
		{token.PLUS, "+"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.INPUT, "input"},
		{token.LPAREN, "("},
		{token.IDENT, "x"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.OUTPUT, "output"},
		{token.LPAREN, "("},
		{token.STRING, "\"vous avez\""},
		{token.COMMA, ","},
		{token.IDENT, "x"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.END, "EndPg"},
		{token.SEMICOLON, ";"},
		{token.EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}

