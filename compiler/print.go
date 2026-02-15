package compiler

import (
	"strings"

)
func Process(content string) string {
	lines := strings.Split(content, "\n")
	var result strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "print ") {
			toPrint := strings.TrimPrefix(trimmed, "print ")
			result.WriteString("fmt.Println(" + toPrint + ")\n")
		} else {
			result.WriteString(line + "\n")
		}
	}
	return result.String()		
}