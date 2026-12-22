package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	bank "github.com/NazarBaktybay/Assignment1_NazarBaktybay_AP/Bank"
	company "github.com/NazarBaktybay/Assignment1_NazarBaktybay_AP/Company"
	library "github.com/NazarBaktybay/Assignment1_NazarBaktybay_AP/Library"
	shapes "github.com/NazarBaktybay/Assignment1_NazarBaktybay_AP/Shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine(prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(scanner.Text())
}

func readUint(prompt string) uint64 {
	for {
		value, err := strconv.ParseUint(readLine(prompt), 10, 64)
		if err == nil {
			return value
		}
		fmt.Println("Please enter a whole non-negative number.")
	}
}

func readAmount(prompt string) float64 {
	for {
		value, err := strconv.ParseFloat(readLine(prompt), 64)
		if err == nil && value >= 0 && value <= 1e12 {
			return value
		}
		fmt.Println("Please enter a valid non-negative number.")
	}
}

func report(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

func libraryMenu(lib *library.Library) {
	for {
		fmt.Println("\n--- Library ---")
		fmt.Println("1. Add book\n2. Borrow book\n3. Return book\n4. List available books\n0. Back")
		switch readLine("Choose: ") {
		case "1":
			book := library.Book{
				ID:     readLine("ID: "),
				Title:  readLine("Title: "),
				Author: readLine("Author: "),
			}
			report(lib.AddBook(book), "Book added.")
		case "2":
			report(lib.BorrowBook(readLine("Book ID: ")), "Book borrowed.")
		case "3":
			report(lib.ReturnBook(readLine("Book ID: ")), "Book returned.")
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s: %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func showShapes() {
	list := []shapes.Shape{
		shapes.Rectangle{Width: 4, Height: 6},
		shapes.Circle{Radius: 3},
		shapes.Square{Side: 5},
		shapes.Triangle{A: 3, B: 4, C: 5},
	}

	fmt.Println("\n--- Shapes ---")
	for _, s := range list {
		fmt.Printf("%T %+v: area = %.2f, perimeter = %.2f\n", s, s, s.Area(), s.Perimeter())
	}
}

func companyMenu(comp *company.Company) {
	for {
		fmt.Println("\n--- Company ---")
		fmt.Println("1. Add full-time employee\n2. Add part-time employee\n3. List employees\n0. Back")
		switch readLine("Choose: ") {
		case "1":
			e := company.FullTimeEmployee{
				ID:     readUint("ID: "),
				Name:   readLine("Name: "),
				Salary: readUint("Salary (KZT): "),
			}
			report(comp.AddEmployee(e.ID, e), "Employee added.")
		case "2":
			e := company.PartTimeEmployee{
				ID:          readUint("ID: "),
				Name:        readLine("Name: "),
				HourlyRate:  readUint("Hourly rate (KZT): "),
				HoursWorked: readAmount("Hours worked: "),
			}
			report(comp.AddEmployee(e.ID, e), "Employee added.")
		case "3":
			employees := comp.ListEmployees()
			if len(employees) == 0 {
				fmt.Println("No employees yet.")
			}
			for _, details := range employees {
				fmt.Println(details)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func bankMenu(account *bank.BankAccount) {
	for {
		fmt.Println("\n--- Bank ---")
		fmt.Println("1. Deposit\n2. Withdraw\n3. Show balance\n4. Transaction history\n5. Run sample transactions\n0. Back")
		switch readLine("Choose: ") {
		case "1":
			report(account.Deposit(readAmount("Amount: ")), "Deposit successful.")
		case "2":
			report(account.Withdraw(readAmount("Amount: ")), "Withdrawal successful.")
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "5":
			sample := []bank.Transaction{
				{Type: bank.DepositType, Amount: 1000},
				{Type: bank.WithdrawType, Amount: 300},
				{Type: bank.WithdrawType, Amount: 1000000},
			}
			for _, err := range account.ProcessTransactions(sample) {
				fmt.Println("Error:", err)
			}
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}

func main() {
	lib := library.NewLibrary()
	comp := company.NewCompany()
	account := &bank.BankAccount{Owner: "Nazar Baktybay"}

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library\n2. Shapes\n3. Company\n4. Bank\n0. Exit")
		switch readLine("Choose: ") {
		case "1":
			libraryMenu(lib)
		case "2":
			showShapes()
		case "3":
			companyMenu(comp)
		case "4":
			bankMenu(account)
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
