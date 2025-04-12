lexer grammar MinisoftLexer;

// Keywords
FN : 'fn';
RETURN : 'return';
MAINPRGRM  : 'MainPrgrm';
INT_TYPE   : 'Int';
FLOAT_TYPE : 'Float';
VAR        : 'Var';
LET        : 'let';
DEFINE     : '@define';
CONST      : 'Const';
BEGIN_PROG : 'BeginPg';
END_PROG   : 'EndPg';
IF         : 'if';
THEN       : 'then';
ELSE       : 'else';
DO         : 'do';
WHILE      : 'while';
FOR        : 'for';
FROM       : 'from';
TO         : 'to';
STEP       : 'step';
INPUT      : 'input';
OUTPUT     : 'output';
AND        : 'AND';
OR         : 'OR';
NOT        : '!';

// Operators
PLUS       : '+';
MINUS      : '-';
MULT       : '*';
DIV        : '/';

// Comparison operators
GT         : '>';
LT         : '<';
GTE        : '>=';
LTE        : '<=';
EQ         : '==';
NEQ        : '!=';
EQUALS     : '=';

// Delimiters
LBRACE     : '{';
RBRACE     : '}';
COLON      : ':';
ASSIGN     : ':=';
LBRACK     : '[';
RBRACK     : ']';
SEMICOLON  : ';';
COMMA      : ',';
LPAREN     : '(';
RPAREN     : ')';
DOT        : '.';

// Literals
// Updated identifier rule to match specifications
// First character can be uppercase or lowercase
// Subsequent characters can only be lowercase, numbers, or underscore
ID : [a-zA-Z] (([a-z0-9] | '_' [a-z0-9])* [a-z0-9]?)? ;

// Number rules
ENTIER_S   : LPAREN [ \t\r\n]* [+-] [ \t\r\n]* [0-9]+ [ \t\r\n]* RPAREN;  
REEL_S     : LPAREN [ \t\r\n]* [+-] [ \t\r\n]* [0-9]+ DOT [0-9]+ [ \t\r\n]* RPAREN;
ENTIER     : [0-9]+;  
REEL       : [0-9]+ DOT [0-9]+;  

// String
STRING     : '"' (~["\r\n\\] | EscapeSequence)* '"';

// Comment rules
COMMENT_SINGLE : '<' [ \t\r\n]* '!-' ~[\r\n]*? '-' [ \t]* '!>' -> skip;
COMMENT_MULTI  : '{--' .*? '--}' -> skip;

// Whitespace
WS         : [ \t\r\n]+ -> skip;

fragment EscapeSequence
    : '\\' [btnfr"'\\]
    | '\\' ([0-3]? [0-7])? [0-7]
    | '\\' 'u'+ HexDigit HexDigit HexDigit HexDigit
    ;

fragment HexDigit
    : [0-9a-fA-F]
    ;