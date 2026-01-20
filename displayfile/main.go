package main

import (
	"fmt"
	"os"
)

func main() {
	x := os.Args
	if len(x) == 1 {
		fmt.Println("File name missing")
	} else if len(x) > 2 {
		fmt.Println("Too many arguments")
	} else {
		file, _ := os.Open(x[1])
		arr := make([]byte, 14)
		file.Read(arr)
		fmt.Println(string(arr))
		file.Close()
	}
}
