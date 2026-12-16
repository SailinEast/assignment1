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
	"strconv"
	"strings"

	"github.com/SailinEast/assignment1/library"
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
			panic("not implemented")
		case Company:
			panic("not implemented")
		case Bank:
			panic("not implemented")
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
