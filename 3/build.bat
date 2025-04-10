@echo off
echo Building Minisoft Compiler...

REM Generate parser code
echo Generating parser code...
java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftLexer.g4
java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftParser.g4

REM Build the compiler
echo Building compiler...
go build -o minisoft.exe

echo Done! 