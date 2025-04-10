@echo off
echo Generating parser code...
java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftLexer.g4
java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -o parser grammar/MinisoftParser.g4
echo Done! 