package file

import (
	"fmt"
	"os"
	"goscript/compiler"
)
func main() {
	if len(os.Args) < 2 {
		 fmt.Println("Usage: goscript <file.gs>")
		 return
	}
	filename := os.Args[1]
	content, err := os.ReadFile(filename)
	if err!= nil {
		fmt.Println("error reading file:", err)
		return
	}
	result := compiler.Process(string(content))
     fmt.println(result)
}
