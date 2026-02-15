package compiler

import (
	"strings"
)

func IsConstant(line string) bool {
	return strings.HasPrefix(line, "const ")
}
func HandleConstant(line string) string {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return line 
	}
	constName := strings.TrimSpace(parts[0][len("const "):])
	constValue := strings.TrimSpace(parts[1])
	return "    const " + constName + " = " + constValue + "\n"
}