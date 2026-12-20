package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/erajgjkdhdi8u/assignment1/bank"
	"github.com/erajgjkdhdi8u/assignment1/company"
	"github.com/erajgjkdhdi8u/assignment1/library"
	"github.com/erajgjkdhdi8u/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := bank.BankAccount{AccountNumber: "A1", HolderName: "Student"}

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Enter your choice: ")
		if !scanner.Scan() {
			return
		}

		switch scanner.Text() {
		case "1":
			lib.Run(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			account.Run(scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
