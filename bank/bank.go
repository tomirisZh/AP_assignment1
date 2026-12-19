package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func NewBankAccount(number, holder string, initialBalance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       initialBalance,
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("DEPOSIT +%.2f (balance: %.2f)", amount, a.Balance))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, fmt.Sprintf("WITHDRAW -%.2f (balance: %.2f)", amount, a.Balance))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func RunMenu() {
	acc := NewBankAccount("KZ001", "Tomiris", 0)
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\nBank")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		switch readLine(reader) {
		case "1":
			fmt.Print("Amount: ")
			amt, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Deposit(amt); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposited.")
			}
		case "2":
			fmt.Print("Amount: ")
			amt, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Withdraw(amt); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawn.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				for _, t := range acc.Transactions {
					fmt.Println(t)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
