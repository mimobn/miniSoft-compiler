MainPrgm L3_software;
	Var
	let x, y, z: Int;
	let A, B: [Int; 10];
	@define Const Software: Int = 91;
	BeginPg
	{
		x := 5;
		x := -4;
		x := (-4);
		y := x + 10;
		if (y > 5) then {
			output("Value of y: ", y);
		} else {
			output("y is too small");
		}
		do {
			x := x - 1;
		} while (x > 0);
	}
	EndPg;
	< !- This is a comment -!>
	{-- Multi-line
	comment --}
	