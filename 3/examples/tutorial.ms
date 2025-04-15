MainPrgrm squares;
Var
let values: [Int; 3];
let square = fn(x: Int): Int { return x * x; };
BeginPg
    for i from 0 to 2 do {
        values[i] := square(i + 1);
        output("Square: ", values[i]);
    }
EndPg;

