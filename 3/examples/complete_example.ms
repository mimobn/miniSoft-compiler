{-- This is a complete example demonstrating all features of Minisoft language --}

MainPrgrm example;

Var
{-- Variable declarations with different types --}
let x: Int;
let y, z: Int;
let a: Float;
let b: [Int; 10];
@define Const pi: Float = 3.14;
@define Const max_value: Int = 100;
@define Const negative_value: Int = (-5);

BeginPg
    {-- Basic arithmetic operations --}
    x := 5;
    y := 10;
    z := 2.5;
    a := 3.14;

    {-- Using signed numbers --}
    x := (+15);
    y := (-20);
    a := (+3.14);
    a := (-2.718);

    {-- Complex expressions with parentheses --}
    x := (5 + 3) * 2;
    y := (10 - 4) / 2;
    a := (2.5 + 1.5) * 3;

    {-- Array operations --}
    b[0] := 1;
    b[1] := 2;
    b[2] := 3;

    {-- Input operations --}
    input(x);
    input(y);
    input(a);
    input(b[3]);

    {-- Output operations --}
    output("Value of x: ", x);
    output("Value of y: ", y);
    output("Value of a: ", a);
    output("Value of b[0]: ", b[0]);
    output("Sum of x and y: ", (x + y));
    output("Double of a: ", (a * 2));
    output("Negative value: ", negative_value);

    {-- Comparison operators examples --}
    if (x < y) then {
        output("x is less than y");
    }

    if (x <= y) then {
        output("x is less than or equal to y");
    }

    if (x > y) then {
        output("x is greater than y");
    }

    if (x >= y) then {
        output("x is greater than or equal to y");
    }

    if (x == y) then {
        output("x is equal to y");
    }

    if (x != y) then {
        output("x is not equal to y");
    }

    {-- Logical operations with comparison operators --}
    if ((x > y) AND (y > 0)) then {
        output("x is greater than y and y is positive");
    } else {
        output("Condition not met");
    }

    if ((x > 0) OR (y > 0)) then {
        output("At least one variable is positive");
    }

    if (!(x < 0)) then {
        output("x is not negative");
    }

    {-- Complex logical conditions with comparisons --}
    if ((x > 0) AND (y > 0) AND !(z < 0)) then {
        output("All conditions met");
    }

    {-- Do-While loop with comparison --}
    do {
        x := x - 1;
        output("Decremented x: ", x);
    } while ((x > 0) AND (y > 0));

    {-- For loop with step --}
    for i from 1 to 10 step 2 do {
        output("Loop counter i: ", i);
    }

    {-- For loop without step --}
    for j from 0 to 5 do {
        output("Loop counter j: ", j);
    }
EndPg; 