{-- This example demonstrates three types of errors in Minisoft --}

MainPrgrm all_errors;

Var
    let x: Int;
    let y: Float;
    let z: [Int; 10];
    let a, b: Int;

BeginPg
    {-- Section 1: Lexical Errors --}
    {-- These are errors in the basic building blocks of the language --}
    x := 123.45;      {-- Integer variable assigned float value --}
    y := 1.2.3;       {-- Invalid float format --}
    z[0] := 0x1A;     {-- Hexadecimal not supported --}
    x := 5 % 2;       {-- Modulo operator not supported --}
    let 123var: Int;  {-- Identifier can't start with number --}
    let var@name: Int; {-- Invalid character in identifier --}
    output("Unclosed string); {-- Unclosed string literal --}
    {-- Unclosed comment

    {-- Integer range errors --}
    x := (32768);     {-- Integer too large (max is 32767) --}
    x := (-32769);    {-- Integer too small (min is -32768) --}
    x := (50000);     {-- Integer way too large --}
    x := (-40000);    {-- Integer way too small --}

    {-- Section 2: Syntactical Errors --}
    {-- These are errors in the structure of the language --}
    x := 5 + * 3;     {-- Invalid operator sequence --}
    if x > y then     {-- Missing opening brace --}
        output("x is greater");
    }                 {-- Missing if statement --}
    do {              {-- Missing while condition --}
        x := x - 1;
    }
    for i from 1 to   {-- Incomplete for loop --}
        output(i);
    }
    let x: Int := 5;  {-- Invalid variable declaration syntax --}
    output(x, y,);    {-- Trailing comma --}

    {-- Section 3: Semantic Errors --}
    {-- These are errors in the meaning of the program --}
    x := y;           {-- Type mismatch: Float assigned to Int --}
    z[10] := 5;       {-- Array index out of bounds --}
    output(a + b);    {-- Using uninitialized variables --}
    if x then         {-- Using Int in boolean context --}
        output("x is true");
    endif
    for i from 1 to 10 do {-- Using undeclared variable i --}
        output(i);
    endfor
    let x: Int;       {-- Variable redeclaration --}
    x := 5 / 0;       {-- Division by zero --}
    y := 3.14 / 0.0;  {-- Division by zero (float) --}
    z[0] := 10 / (5 - 5); {-- Division by zero (expression) --}
EndPg; 