# miniSoft-compiler
creating a go compiler for miniSoft a language created at USTHB 

# ✅ To-Do's

## **🚀 Phase 1: Project Setup**
- [x] Set up a Go project 
- [ ] Choose WebAssembly build system: 
- [x] Create a simple file for testing
- [ ] Set up a test framework 
---

## **📝 Phase 2: Build the Compiler Components**
### **1️⃣ Lexical Analysis (Lexer)**
- [x] Define token types (keywords, identifiers, numbers, symbols)
- [x] Implement a **lexer** to convert source code into tokens
- [x] Handle whitespace and unexpected tokens
- [x] Write tests for the lexer
- [ ] Handle comments

### **2️⃣ Syntax Analysis (Parser)**
- [ ] Define an **Abstract Syntax Tree (AST)** structure
- [ ] Implement a **recursive descent parser**
- [ ] Handle **expressions (`1 + 2 * 3`)** and **statements (`print(x);`)**
- [ ] Write tests for the parser

### **3️⃣ Semantic Analysis**
- [ ] Implement **semantic checks** (undefined variables, type mismatches)
- [ ] Create a **symbol table** for variable tracking
- [ ] Validate function calls and return types
- [ ] Write tests for the semantic analyzer

---

## **🌐 Phase 3: Web-Based Interface**
### **Live Editor & Code Checking**
- [ ] Set up a **basic web UI** (HTML + JavaScript)
- [ ] Add a **textarea for writing Minisoft code**
- [ ] Create a **"Check Code" button** that calls the compiler
- [ ] Integrate **WebAssembly (WASM) to run the lexer/parser in the browser**
- [ ] Display **syntax & semantic errors in real time**

### **AST Visualization**
- [ ] Choose a visualization library (**D3.js, Cytoscape.js, or Viz.js**)
- [ ] Convert the **AST into a JSON format**
- [ ] Render the AST as a **tree structure** in the browser

---

## **🛠️ Phase 4: Debugging & Optimization**
- [ ] Optimize the **lexer & parser for speed**
- [ ] Improve error reporting (line numbers, suggestions)
- [ ] Reduce **WebAssembly file size** (if needed)
- [ ] Add logging/debugging tools

---

## **🚀 Final Phase: Deployment & Documentation**
- [ ] Host the web editor on **GitHub Pages / Vercel / Netlify**
- [ ] Write **documentation** for Minisoft (syntax, usage)
- [ ] Create a **demo video or tutorial**
- [ ] Share Minisoft with developers! 🎉
