parser grammar MinisoftParser;

options { tokenVocab=MinisoftLexer; }

program
    : MAINPRGRM ID SEMICOLON VAR declaration* BEGIN_PROG instructions END_PROG SEMICOLON EOF
    ;

block
    : LBRACE instructions RBRACE
    ;

declaration
    : declarationList SEMICOLON
    ;

declarationList
    : LET ID (COMMA ID)* COLON (type | LBRACK type SEMICOLON ENTIER RBRACK)
    | LET ID EQUALS FN LPAREN parameters? RPAREN COLON type LBRACE RETURN expression SEMICOLON RBRACE
    | DEFINE CONST ID COLON type EQUALS constant
    ;

parameters : ID COLON type (COMMA ID COLON type)* ;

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
    : (instruction SEMICOLON?)*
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
    | call
    | NOT LPAREN expression RPAREN
    ;

call : ID LPAREN (expression (COMMA expression)*)? RPAREN ;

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