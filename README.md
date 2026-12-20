# Assignment 1 - Go Basics (study reference)

This is an AI-generated learning example, not an independent assignment submission.

## How to run

Open a terminal in the project folder and run:

```sh
go run .
```

To check the code:

```sh
go fmt ./...
go vet ./...
go build ./...
```

The reference was tested with Go 1.23.2. The course asks for Go 1.26 or newer.

## Exercise 1 - Library

Choose 1 from the main menu. Example session (repeated menus omitted):

```text
Enter your choice: 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
Enter your choice: 4
B1 The Go Programming Language Donovan
Enter your choice: 2
ID: B1
Success.
Enter your choice: 4
No available books.
Enter your choice: 3
ID: B1
Success.
```

## Exercise 2 - Shapes

Choose 2 from the main menu:

```text
shapes.Rectangle area: 12.00 perimeter: 14.00
shapes.Circle area: 3.14 perimeter: 6.28
shapes.Square area: 4.00 perimeter: 8.00
shapes.Triangle area: 6.00 perimeter: 12.00
```

## Exercise 3 - Company

Choose 3 from the main menu. Employee order may vary because a map is used.

```text
ID: 1, Name: Alikhan, Full-time salary: 300000.00
ID: 2, Name: Dias, Part-time rate: 2000.00, Hours: 80.00
Error: employee already exists
```

## Exercise 4 - Bank

Choose 4 from the main menu. Example session (repeated menus omitted):

```text
Enter your choice: 1
Amount: 5000
Success.
Enter your choice: 2
Amount: 2000
Success.
Enter your choice: 1
Amount: 0
Error: invalid amount
Enter your choice: 2
Amount: 6000
Error: not enough money
Enter your choice: 3
Balance: 3000.00
Enter your choice: 4
Deposit: 5000.00
Withdraw: 2000.00
```
