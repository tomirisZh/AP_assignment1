1. **Collections (`map` vs `slice`):** 
In `library/library.go`, `Library.books` is stored as `map[string]Book` because books are added, checked for duplicates, borrowed, and returned by `ID`, giving fast lookup by key. In `bank/bank.go`, `BankAccount.Transactions` is a `[]string` slice because transaction history is a chronological log where each successful operation is appended at the end. Swapping them would make duplicate/ID checks in `Library` require scanning a slice, while a map in `BankAccount` would lose natural order or require artificial keys.

2. **Pointer receiver:** 
In `library/library.go`, `(*Library).BorrowBook` uses a pointer receiver so changes to `l.books` apply to the actual `Library` instance, and similarly `(*BankAccount).Deposit` and `(*BankAccount).Withdraw` in `bank/bank.go` use pointer receivers to update `Balance` and `Transactions`. With a value receiver, Go operates on a copy of the struct value, so mutations would not reliably persist for the caller. I verified this by keeping mutating methods on pointer receivers and testing state changes through the console menus.

3. **Polymorphism in `Company`:**
 In `company/company.go`, `Company.employees` uses `map[uint64]Employee`, where `Employee` defines `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails() string` with their own formatting. When `ListEmployees()` loops over the map and calls `emp.GetDetails()`, Go dispatches to the concrete type's method automatically without needing a type switch.

4. **Change request (not implemented):** 
To list available books in insertion order, I would add an `order []string` slice of book IDs to `Library` in `library/library.go` while keeping `books map[string]Book`. `AddBook` would append `b.ID` to `order` only when insertion succeeds, and `ListAvailableBooks` would iterate over `order`, look up each ID in `books`, and include books where `!book.IsBorrowed`.

5. **Checkpoint (self-check):** 
Because this was a self-check rather than an in-class laptop swap, I ran the five checks manually: `go run .` started the top menu with no `go vet ./...` issues; `Library` rejected duplicate IDs and missing-book borrows; `Shapes` printed `area: 6.00` and `perimeter: 12.00` for a 3-4-5 triangle; `Bank` rejected `0` deposit and overdraft and kept only successful entries in history. Clear names in the code include `ListAvailableBooks` and `Withdraw`; less clear ones are short loop variables like `sh` or `acc` in demo/menu helpers. After the check, I documented the sample sessions in `README.md` and recorded the self-check results here.

## Checkpoint – week 2 practice, 20.12.2026

Tomiris Zhumagazy, SE-2516. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 6, ~ 0, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many are out? – 3/3 tests in 10:00.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                                                                                                      |
| --- | -------------------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | Ran go run ., opened 1 (Library), 2 (Shapes), 3 (Company), and 4 (Bank), exited with 0, then ran go vet ./... with empty output.                                                                                                                          |
| 2   | Library errors       | Passed | Checked library/library.go: adding B1 twice returns book with ID B1 already exists, and borrowing missing X9 returns book X9 not found.                                                                                                                   |
| 3   | Shapes 3-4-5         | Passed | Ran 2 (Shapes) in go run .: shapes.Triangle printed area: 6.00 and perimeter: 12.00                                                                                                                                                                       |
| 4   | Bank edge cases      | Passed | Checked bank/bank.go: Deposit(0) returns an error without modifying state, Deposit(100) updates balance to 100.00 and appends one deposit entry, Withdraw(150) returns insufficient funds without appending, so history contains only the 100.00 deposit. |

- The clearest name, and why: ListAvailableBooks — immediately shows both the action and what slice it returns
- The least clear name, and why: acc in bank.RunMenu — short abbreviation, not immediately obvious without context that it is a *BankAccount instance

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Forget make              | L2   | Maps                  | ✓      | In library/library.go, NewLibrary currently initializes books with make(map[string]Book). If I change it to return &Library{} without make, AddBook will still pass the duplicate check l.books[b.ID], because reading from a nil map is safe, but it will panic on l.books[b.ID] = b with assignment to entry in nil map. After running that experiment, I undo the change and keep make(map[string]Book) in NewLibrary so RunMenu can store books normally                                                                             | yes              |
| One loop, four shapes    | S3   | Interfaces            | ✓      | In shapes/shapes.go, RunDemo loops over list := []Shape{...} using for _, sh := range list and prints each shape's dynamic type name with the %T verb in fmt.Printf (such as shapes.Rectangle), along with sh.Area() and sh.Perimeter(). Before running, I plan to append Square{Side: 5} to list in RunDemo to verify the loop handles an extra shape. After running go run . to confirm it prints shapes.Square with its area and perimeter, I can keep or undo that extra entry depending on whether I want the demo output unchanged | yes              |
| Why a map, why a slice?  | L2   | Maps                  | ✓      | In library/library.go, BorrowBook relies on direct key lookup with book, exists := l.books[id], which would degrade into a linear scan if books were turned into a slice. In bank/bank.go, RunMenu prints history in chronological order with for _, t := range acc.Transactions, which would lose ordering guarantees and require synthetic keys or sorting if Transactions were changed to a map. Keeping a map for books and a slice for transaction history matches both access patterns directly.                                   | yes              |
| Which GetDetails?        | C5   | Interfaces            | ✓      | In company/company.go, ListEmployees iterates over c.employees with for _, emp := range c.employees and prints emp.GetDetails(). Dynamic dispatch picks the concrete implementation—FullTimeEmployee.GetDetails formats MonthlySalary, while PartTimeEmployee.GetDetails calculates and formats HourlyRate and HoursWorked. Temporarily writing emp.MonthlySalary inside the loop fails go build because Employee is an interface and does not declare a MonthlySalary field                                                             | yes              |
| A book that is not there | L4   | Errors and edge cases | ✓      | Error: book X9 not found Error: book <ID> is not borrowed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | yes              |
| x = append(x, …)         | B5   | Slices and append     | ✓      | New entries are added to history inside Deposit and Withdraw using a.Transactions = append(a.Transactions, ...). Temporarily dropping a.Transactions =  makes go build fail with an unused []string return value error. I must assign the result back because append returns a slice header reflecting the updated length (and potentially a new backing array), so leaving it unassigned loses the recorded transaction.                                                                                                                | yes              |

### Bug forecast – on my own

| Bug              | My forecast                                                                                                                                                                                                                                                                                                                               | What I saw                                                                                                                                                                                                                                                     | Result |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Circle confusion | In the top-level menu, choosing 2 (Shapes) will print Circle's area equal to its perimeter (2 * math.Pi * c.Radius) instead of math.Pi * c.Radius * c.Radius, so the bug only becomes obvious when Radius is not equal 2 (for example, at Radius = 1, area becomes 6.28 instead of 3.14).                                                 | go vet ./... reported nothing and go run . compiled cleanly. In menu option 2 (Shapes), shapes.Circle printed area: 6.28 and perimeter: 6.28 instead of area: 3.14 and perimeter: 6.28, while Rectangle, Square, and Triangle stayed unchanged.                | ✓      |
| Upside-down list | In the top-level menu, choosing 1 (Library) and then 4 (List available) will print only borrowed books (book.IsBorrowed == true) instead of available ones (!book.IsBorrowed). If no books are borrowed yet, it will show No available books., and after borrowing B1, B1 will appear in List available while unborrowed books are hidden | go vet ./... reported nothing and go run . compiled cleanly. In Library (1) - List available (4), it printed No available books. before any borrow, showed only borrowed books (such as B1) after Borrow, and omitted unborrowed books.                        | ✓      |
| History lies     | In the top-level menu, choosing 4 (Bank), attempting a rejected Withdraw (such as <= 0 or above Balance), and then opening Transaction history will show the failed withdrawal in Transactions even though the method returns an error and Balance stays unchanged                                                                        | go vet ./... reported nothing and go run . compiled cleanly. In Bank (4), an rejected Withdraw (such as <= 0 or exceeding Balance) still returned an error and left Balance unchanged, but Transaction history already contained the recorded withdrawal entry | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                        | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                                            | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found                                                                | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw                                                                | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | fmt.Printf("%T\narea: %.2f\nperimeter: %.2f\n\n", sh, sh.Area(), sh.Perimeter()) | ✓      |
| Key type and value type of the map in Company.                                 | Uint64, Employee                                                                 | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)