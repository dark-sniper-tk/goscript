package compiler

import (
	"strings"
)

func IsFunction(line string) bool {
	return strings.HasPrefix(line, "func ")
}

func Isreturn(line string) bool {
	return strings.HasPrefix(line, "return ")
}