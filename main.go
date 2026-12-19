package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tomirisZh/AP_assignment1/bank"
	"github.com/tomirisZh/AP_assignment1/company"
	"github.com/tomirisZh/AP_assignment1/library"
	"github.com/tomirisZh/AP_assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		text, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(text)
		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu()
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
