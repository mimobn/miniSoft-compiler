MainPrgrm integer_range;

Var
    let x: Int;
    let y: Int;
    let z: Int;

BeginPg
    {-- Valid integer assignments --}
    x := 32767;    {-- Maximum valid value --}
    y := -32768;   {-- Minimum valid value --}
    z := 0;        {-- Zero is valid --}

    {-- Invalid integer assignments --}
    x := 32768;    {-- Too large --}
    y := -32769;   {-- Too small --}
    z := 50000;    {-- Way too large --}
EndPg; 