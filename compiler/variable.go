package compiler

import (
	"fmt"
	"strings"

)
func IsVariable(line string) bool {
    return strings.Contains(line, "=") && !strings.HasPrefix(line, "print ")
}

func HanldeVariable(line string) string {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return line 
	}
	varName := strings.TrimSpace(parts[0])
	varValue := strings.TrimSpace(parts[1])
    return "    var " + varName + " = " + varValue + "\n"