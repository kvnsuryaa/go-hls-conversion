package main

import (
	"fmt"
	"hls_converter/cmd"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go serve")
		return
	}

	switch os.Args[1] {
	case "api":
		cmd.StartAPI()
	default:
		fmt.Println("Usage: go run main.go serve")
	}
}
