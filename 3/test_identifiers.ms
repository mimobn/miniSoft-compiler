< !- Test file for identifier rules -!>

{--
  This file tests the identifier rules:
  - Must start with uppercase or lowercase letter
  - After first position, only lowercase letters, numbers, and underscores allowed
  - Cannot have more than 14 characters
  - Cannot have underscore at the end
  - Cannot have two successive underscores
--}

// Valid identifiers
var valid1 = 10;
var Valid2 = 20;
var valid_3 = 30;
var valid4_ = 40;  // This should be invalid (underscore at end)
var valid5__6 = 50;  // This should be invalid (two successive underscores)
var valid7A = 60;  // This should be invalid (uppercase after first position)
var valid8a = 70;  // This is valid
var valid9_very_long = 80;  // This should be invalid (more than 14 chars)

// Function with valid identifier
function add_numbers(a, b) {
  return a + b;
}

// Function call with valid identifier
var result = add_numbers(5, 3); 