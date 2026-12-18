// Package main provides an entry point to run the exercises
//
// Contains Library, Shapes, Company, Bank exercises.
// Each exercise lives in its own environment and
// data is not stored.
package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/SailinEast/assignment1/bank"
	"github.com/SailinEast/assignment1/company"
	"github.com/SailinEast/assignment1/library"
	"github.com/SailinEast/assignment1/shapes"
)

type Exercise int

const (
	Exit Exercise = iota
	Library
	Shapes
	Company
	Bank
)

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	for {
		option := Exercise(promptInt("\n1-Library, 2-Shapes, 3-Company, 4-Bank, 0-Exit: "))

		switch option {
		case Library:
			displayLibrary()
		case Shapes:
			displayShapes()
		case Company:
			displayCompany()
		case Bank:
			displayBank()
		case Exit:
			return
		default:
			fmt.Println("Pick an option between 0 and 4")
		}
	}
}

func displayLibrary() {
	lib := library.NewLibrary()
	for {
		option := promptInt(
			"\n=== LIBRARY ===\n" +
				"1. Add a book; 2. Borrow; 3. Return; 4. List available; 0. Back\n> ")
		var err error
		switch option {
		case 0:
			return
		case 1:
			book := getBookFromUserInput()
			err = lib.AddBook(book)
			if err == nil {
				fmt.Printf("Added book '%s'.\n", book.Title)
			}
		case 2:
			id := promptString("ID: ")
			err = lib.BorrowBook(id)
			if err == nil {
				fmt.Printf("Borrowed book '%s'.\n", id)
			}
		case 3:
			id := promptString("ID: ")
			err = lib.ReturnBook(id)
			if err == nil {
				fmt.Printf("Returned book '%s'.\n", id)
			}
		case 4:
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				break
			}
			for _, b := range books {
				fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		default:
			fmt.Println("Pick an option between 0 and 4.")
		}
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func displayShapes() {
	shapesList := []shapes.Shape{
		shapes.Rectangle{Width: 12.75, Height: 3.33},
		shapes.Circle{Radius: 0.75},
		shapes.Square{Side: 142.857},
		shapes.Triangle{SideA: 3.0, SideB: 4.0, SideC: 5.0},
	}
	for _, shape := range shapesList {
		fmt.Printf("%-10s area: %10.2f perimeter: %10.2f\n",
			reflect.TypeOf(shape).Name(), shape.Area(), shape.Perimeter())
	}
}

func displayCompany() {
	c := company.NewCompany()
	if err := c.AddEmployee(1, company.FullTimeEmployee{
		ID:            1,
		Name:          "John",
		MonthlySalary: 6767,
	}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, company.PartTimeEmployee{
		ID:          2,
		Name:        "Jane",
		HourlyRate:  6.76,
		HoursWorked: 67,
	}); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}

func displayBank() {
	b := bank.BankAccount{
		AccountNumber: "AM0GU5",
		HolderName:    "Sussus Amogus",
		Balance:       67,
	}
	for {
		option := promptInt("\n=== BANK ===\n" +
			"1. Deposit; 2. Withdraw; 3. Balance; 4. Transaction history; 0. Back\n> ")
		var err error
		switch option {
		case 0:
			return
		case 1:
			amount := promptFloat("Amount to deposit: ")
			err = b.Deposit(amount)
			if err == nil {
				fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, b.GetBalance())
			}
		case 2:
			amount := promptFloat("Amount to withdraw: ")
			err = b.Withdraw(amount)
			if err == nil {
				fmt.Printf("Withdrew %.2f. Balance left: %.2f\n", amount, b.GetBalance())
			}
		case 3:
			fmt.Printf("[%s-%s] Account balance: %.2f\n", b.AccountNumber, b.HolderName, b.GetBalance())
		case 4:
			fmt.Printf("[%s-%s] Transaction history:", b.AccountNumber, b.HolderName)
			if len(b.Transactions) == 0 {
				fmt.Println(" empty")
				break
			}
			for i, t := range b.Transactions {
				fmt.Printf("\n%d. %s", i+1, t)
			}
			fmt.Println()
		default:
			fmt.Println("Pick an option between 0 and 4.")
		}
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func getBookFromUserInput() library.Book {
	return library.Book{
		ID:     promptString("ID: "),
		Title:  promptString("Title: "),
		Author: promptString("Author: "),
	}
}

func promptString(message string) string {
	for {
		fmt.Print(message)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Exit(0)
		}
		if text := strings.TrimSpace(scanner.Text()); text != "" {
			return text
		}
		fmt.Println("Input cannot be empty.")
	}
}

func promptInt(message string) int {
	for {
		raw := promptString(message)
		val, err := strconv.Atoi(raw)
		if err == nil {
			return val
		}
		fmt.Println("Please enter a valid number.")
	}
}

func promptFloat(message string) float64 {
	for {
		raw := promptString(message)
		val, err := strconv.ParseFloat(raw, 64)
		if err == nil {
			return val
		}
		fmt.Println("Please enter a valid number.")
	}
}
