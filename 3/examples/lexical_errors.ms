{-- This example contains various lexical errors to demonstrate the lexer REPL --}

MainPrgrm lexical_errors;

Var
    let x: Int;
    let y: Float;
    let z: [Int; 10];

BeginPg
    {-- Invalid number formats --}
    x := 123.45;      {-- Integer variable assigned float value --}
    y := 1.2.3;       {-- Invalid float format --}
    z[0] := 0x1A;     {-- Hexadecimal not supported --}
    
    {-- Invalid operators --}
    x := 5 % 2;       {-- Modulo operator not supported --}
    y := 2 ** 3;      {-- Power operator not supported --}
    
    {-- Invalid identifiers --}
    let 123var: Int;  {-- Identifier can't start with number --}
    let var@name: Int; {-- Invalid character in identifier --}
    let Var: Int;     {-- Reserved word as identifier --}
    
    {-- Invalid string literals --}
    output("Unclosed string);
    output("Invalid escape \q");
    
    {-- Invalid comments --}
    {-- Unclosed comment
    {-- Nested comment {-- Not allowed --} --}
    
    {-- Invalid array access --}
    z[1.5] := 10;     {-- Float index in array --}
    z[-1] := 20;      {-- Negative index --}
EndPg; 