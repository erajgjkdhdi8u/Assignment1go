package library

import (
	"bufio"
	"fmt"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}
	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}
	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func (l *Library) Run(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n=== Library ===\n1. Add book\n2. Borrow\n3. Return\n4. List available\n0. Back")
		fmt.Print("Enter your choice: ")
		if !scanner.Scan() {
			return
		}
		switch scanner.Text() {
		case "1":
			var b Book
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			b.ID = scanner.Text()
			fmt.Print("Title: ")
			if !scanner.Scan() {
				return
			}
			b.Title = scanner.Text()
			fmt.Print("Author: ")
			if !scanner.Scan() {
				return
			}
			b.Author = scanner.Text()
			err := l.AddBook(b)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2", "3":
			choice := scanner.Text()
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			var err error
			if choice == "2" {
				err = l.BorrowBook(id)
			} else {
				err = l.ReturnBook(id)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Success.")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Println(b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
