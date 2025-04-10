parser grammar MinisoftParser;

options { tokenVocab=MinisoftLexer; }

program
    : MAINPRGRM ID SEMICOLON VAR declaration* BEGIN_PROG instructions END_PROG SEMICOLON
    ;

block
    : LBRACE instructions RBRACE
    ;

declaration
    : declarationList SEMICOLON
    ;

declarationList
    : LET ID COLON type
    | LET ID COMMA ID COLON type
    | LET ID COLON LBRACK type SEMICOLON ENTIER RBRACK
    | DEFINE CONST ID COLON type EQUALS constant
    ;

type
    : INT_TYPE
    | FLOAT_TYPE
    ;

constant
    : ENTIER
    | REEL
    | ENTIER_S
    | REEL_S
    ;

instructions
    : (instruction (SEMICOLON | /* empty for control structures */)?)*
    ;

instruction
    : affectation SEMICOLON
    | condition
    | boucleDo
    | boucleFor
    | lecture SEMICOLON
    | ecriture SEMICOLON
    ;

affectation
    : ID ASSIGN expression
    | ID LBRACK expression RBRACK ASSIGN expression
    ;

expression
    : logicalOr
    ;

logicalOr
    : logicalAnd (OR logicalAnd)*
    ;

logicalAnd
    : equality (AND equality)*
    ;

equality
    : comparison ((EQ | NEQ) comparison)*
    ;

comparison
    : terme ((LT | GT | LTE | GTE) terme)*
    ;

terme
    : facteur ((PLUS | MINUS) facteur)*
    ;

facteur
    : primary ((MULT | DIV) primary)*
    ;

primary
    : ENTIER
    | REEL
    | ENTIER_S
    | REEL_S
    | ID
    | ID LBRACK expression RBRACK
    | LPAREN expression RPAREN
    | NOT LPAREN expression RPAREN
    ;

condition
    : IF LPAREN expression RPAREN THEN block (ELSE block)?
    ;

boucleDo
    : DO block WHILE LPAREN expression RPAREN
    ;

boucleFor
    : FOR ID FROM expression TO expression (STEP expression)? DO block (SEMICOLON)?
    ;

lecture
    : INPUT LPAREN ID RPAREN
    | INPUT LPAREN ID LBRACK expression RBRACK RPAREN
    ;

ecriture
    : OUTPUT LPAREN (STRING (COMMA expression)* | expression) RPAREN
    ; 