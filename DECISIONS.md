# Decisions - study example

These are example answers about the reference code. The technical checks below were run by ChatGPT, not by the student.

## 1. Map and slice

In `library/library.go`, `Library.Books` is a map because each book has its own ID. This makes it easy to find a book by ID without a loop. In `bank/bank.go`, `BankAccount.Transactions` is a slice because new transactions are added at the end. If books were in a slice, finding a book would need a search through the list. A map for transactions would not keep their order by itself.

## 2. Pointer receiver

The `Deposit` method in `bank/bank.go` needs a pointer receiver. It changes the balance and the transaction history of the original account. A value receiver changes a copy, so the original balance stays the same. In a test run by ChatGPT, a deposit of 100 gave a balance of 100 with a pointer receiver and 0 with a value receiver.

## 3. Employee interface

In `company/company.go`, the company uses `map[uint64]Employee`. Both `FullTimeEmployee` and `PartTimeEmployee` have a `GetDetails()` method, so both can be stored in this map. The `ListEmployees()` method uses a loop and calls `GetDetails()` for every employee. Go uses the correct method for each employee type.

## 4. Library insertion order

A map does not keep books in the order they were added. To fix this, I would add a field called `BookIDs []string` to the `Library` struct in `library/library.go`. The `AddBook()` method would add a new ID to this slice only after a successful addition. The `ListAvailableBooks()` method would loop through the IDs, get each book from the map and skip borrowed books. This would keep the original order and still allow easy lookup by ID.

## 5. Checkpoint

In a technical check run by ChatGPT, `go run .` worked and `go vet ./...` showed no errors. The library refused duplicate and missing book IDs, and the 3-4-5 triangle showed an area of 6.00 and a perimeter of 12.00. The bank refused a zero deposit and a withdrawal above the balance, and its history showed only successful operations. `ListAvailableBooks` is a clear name because it tells us which books are listed, but the original receiver name `b` in `bank/bank.go` was less clear. After this technical check, ChatGPT renamed it to `account` and ran the checks again; the behavior did not change. The student still needs to perform a personal self-check and confirm or update these example explanations in their own words.
