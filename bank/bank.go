package bank

import (
	"bufio"
	"fmt"
	"math"
	"strconv"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	if math.IsInf(b.Balance+amount, 0) {
		return fmt.Errorf("balance too large")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	if amount > b.Balance {
		return fmt.Errorf("not enough money")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Withdraw: %.2f", amount))
	return nil
}
func (b BankAccount) GetBalance() float64 { return b.Balance }
func (b *BankAccount) Run(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n=== Bank Account ===\n1. Deposit\n2. Withdraw\n3. Balance\n4. Transaction history\n0. Back")
		fmt.Print("Enter your choice: ")
		if !scanner.Scan() {
			return
		}
		switch scanner.Text() {
		case "1", "2":
			choice := scanner.Text()
			fmt.Print("Amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Invalid number")
				continue
			}
			if choice == "1" {
				err = b.Deposit(amount)
			} else {
				err = b.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Success.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", b.GetBalance())
		case "4":
			if len(b.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for _, t := range b.Transactions {
				fmt.Println(t)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
