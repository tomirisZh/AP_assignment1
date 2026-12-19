Assignment 1 – Go Basics

Repository: https://github.com/tomirisZh/AP_assignment1

How to run
Run from the `assignment1` folder:

```bash
gofmt -w .
go vet ./...
go run .

Top-level menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit.

Sample sessions
1. Library
Main Menu
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 1
Library
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Copy
Author: Author
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 0

2. Shapes
Main Menu
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 2
shapes.Rectangle
area: 12.00
perimeter: 14.00

shapes.Circle
area: 3.14
perimeter: 6.28

shapes.Square
area: 4.00
perimeter: 8.00

shapes.Triangle
area: 6.00
perimeter: 12.00

3. Company
Main Menu
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 3
Error: employee with ID 1 already exists
FullTime #1 Dana | salary: 500000.00
PartTime #2 Arman | rate: 5000.00 | hours: 40.0 | total: 200000.00

4. Bank
Main Menu
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 4

Bank
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 500
Deposited.
> 2
Amount: 1000
Error: insufficient funds
> 4
DEPOSIT +500.00 (balance: 500.00)
> 0