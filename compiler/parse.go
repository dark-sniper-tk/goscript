package compiler

import (
    "strings"
)

type Parser struct {
    result  strings.Builder
	functions strings.Builder
    indent  int
    inIf    bool
    inElse  bool
    inBlock bool
	inWhile  bool
	inFor	bool
	inFunction bool
	functionName string 
}

func NewParser() *Parser {
    return &Parser{
        indent: 0,
        inIf:   false,
        inElse: false,
    }
}

func (p *Parser) WriteHeader() {
    p.result.Reset()
}
func (p *Parser) WriteFooter() {
  p.result.WriteString(p.functions.String())
    p.result.WriteString("\n")
     if !p.hasPackage || strings.Contains(p.result.String(), "package main") {
        p.result.WriteString("func main() {\n")
        p.indent = 1
    }
}
func (p *Parser) Finalize() string {
    if p.indent > 0 {
        p.result.WriteString("}\n")
    }
    return p.result.String()
}
func (p *Parser) ProcessLine(line string) {
    trimmed := strings.TrimSpace(line)
    
    if trimmed == "" {
        return
    }
     if strings.HasPrefix(trimmed, "package ") {
        p.hasPackage = true
        p.addLine(line) 
        return
    }
     if strings.HasPrefix(trimmed, "import ") {
        p.hasImport = true
        p.addLine(line) 
        return
    }
    if strings.HasPrefix(trimmed, "if ") {
        p.handleIf(trimmed)
        return
    }

    if trimmed == "else" || strings.HasPrefix(trimmed, "else ") {
        p.handleElse(trimmed)
        return
    }
       if trimmed == "}" {
        p.handleCloseBrace()
        return
    }
    if trimmed == "{" {
        p.handleOpenBrace()
        return
    }
	if strings.HasPrefix(trimmed, "while ") {
		p.handleWhile(trimmed)
		return
	}
	if strings.HasPrefix(trimmed, "for ") {
		p.handleFor(trimmed)
		return
	}
      if strings.HasPrefix(trimmed, "fn ") {
        p.handleFunction(trimmed)
        return
    }
	 if strings.HasPrefix(trimmed, "return ") {
        p.handleReturn(trimmed)
        return
    }
    if strings.HasPrefix(trimmed, "type ") {
        p.addLine(line)
        return
    }
      if strings.HasPrefix(trimmed, "//") {
        return
    }
    p.addLine(trimmed)
}

func (p *Parser) handleIf(line string) {
    if strings.HasSuffix(line, "{") {
        line = line[:len(line)-1]
        p.inBlock = true
    }
    
    p.addLine(line + " {")
    p.indent++
    p.inIf = true
}

func (p *Parser) handleElse(line string) {
    p.indent-- 
    
    if strings.Contains(line, "if") {
        p.addLine("} else " + strings.TrimPrefix(line, "else "))
        p.inIf = true
    } else {
    
        p.addLine("} else {")
        p.inElse = true
    }
    p.indent++
}

func (p *Parser) handleOpenBrace() {
    p.addLine("{")
    p.indent++
    p.inBlock = true
}

func (p *Parser) handleCloseBrace() {
    p.indent--
    p.addLine("}")
    p.inIf = false
    p.inElse = false
    p.inBlock = false
	p.inWhile = false
	p.inFor = false
}

func (p *Parser) handleWhile(line string) {
	p.addLine(line + " {")
	p.indent++
	p.inWhile = true
}

func (p *Parser) handleFor(line string) {
     loopParts := strings.TrimPrefix(line, "for ")
	 parts := strings.SplitN(loopParts, " in ", 2)
	 if len(parts) != 2 {
		 p.addLine(line)
		 return
	 }
	 varName := strings.TrimSpace(parts[0])
	 iterable := strings.TrimSpace(parts[1])
	 iterable = convertList(iterable)
	 p.addLine("for _, " + varName + " := range " + iterable + " {")
	 p.indent++
	 p.inFor = true
	 p.inBlock = true
}
func convertList(listStr string) string {
    if strings.HasPrefix(listStr, "[]") {
        return listStr
    }
        if strings.HasPrefix(listStr, "[") && strings.HasSuffix(listStr, "]") {
        inner := strings.Trim(listStr, "[]")
        return "[]int{" + inner + "}"
    }
	return listStr
}
func (p *Parser) addLine(line string) {
   
    for i := 0; i < p.indent; i++ {
        p.result.WriteString("    ")
    }
    p.result.WriteString(line)
    p.result.WriteString("\n")
}

func (p *Parser) GetResult() string {
    return p.result.String()
}

func (p *Parser) handleFunction(line string) {
    signature := strings.TrimPrefix(line, "fn ")
    openParen := strings.Index(signature, "(")
    closeParen := strings.Index(signature, ")")
    
    if openParen == -1 || closeParen == -1 {
        p.addLine("// Invalid function: " + line)
        return
    }
    
    funcName := strings.TrimSpace(signature[:openParen])
    paramsStr := signature[openParen+1 : closeParen]
    afterParams := strings.TrimSpace(signature[closeParen+1:])
    
   
    returnType := ""
    if strings.HasPrefix(afterParams, "int") {
        returnType = "int"
    } else if strings.HasPrefix(afterParams, "string") {
        returnType = "string"
    } else if strings.HasPrefix(afterParams, "float") {
        returnType = "float64"
    } else if strings.HasPrefix(afterParams, "bool") {
        returnType = "bool"
    }
    var goParams []string
    if paramsStr != "" {
        paramList := strings.Split(paramsStr, ",")
        for _, param := range paramList {
            param = strings.TrimSpace(param)
            parts := strings.Fields(param)
            
            if len(parts) == 2 {
              
                goParams = append(goParams, param)
            } else {
               
                goParams = append(goParams, parts[0]+" interface{}")
            }
        }
    }
    
   
    funcSig := "func " + funcName + "(" + strings.Join(goParams, ", ") + ")"
    if returnType != "" {
        funcSig += " " + returnType
    }
    
 
    p.functions.WriteString(funcSig + " {\n")
    
  
    p.inFunction = true
    p.functionName = funcName
    p.indent = 1
}
func (p *Parser) handleReturn(line string) {
    retValue := strings.TrimPrefix(line, "return ")
    for i := 0; i < p.indent; i++ {
        p.functions.WriteString("    ")
    }
    p.functions.WriteString("return " + retValue + "\n")
}