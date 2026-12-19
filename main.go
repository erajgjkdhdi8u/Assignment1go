package main

import "fmt"

func main() {
	var choice string

	for {
		fmt.Println("=== Assignment 1 ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Enter your choice: ")

		_, err := fmt.Scan(&choice)
		if err != nil {
			return
		}

		switch choice {
		case "1":
			fmt.Println("Library")
		case "2":
			fmt.Println("Shapes")
		case "3":
			fmt.Println("Company")
		case "4":
			fmt.Println("Bank")
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
