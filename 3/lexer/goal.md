## The lexer should parse all this program into tokens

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

