@echo off
cd /d "%~dp0"
java -jar antlr-4.13.2-complete.jar -Dlanguage=Go -visitor -Xexact-output-dir -o parser grammar/MinisoftLexer.g4 grammar/MinisoftParser.g4
exit /b %errorlevel%
