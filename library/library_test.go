package library

import (
	"slices"
	"testing"
)

type env struct {
	lib   *Library
	books [2]Book
}

func newEnv() *env {
	return &env{
		lib: NewLibrary(),
		books: [2]Book{
			{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false},
			{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
		},
	}
}

func (e *env) init() {
	for _, book := range e.books {
		_ = e.lib.AddBook(book)
	}
}

func TestLibrary_AddBook(t *testing.T) {
	env := newEnv()
	emptyBook := Book{ID: "\n", Title: "\r\n", Author: "   \n  \r\n", IsBorrowed: false}

	err := env.lib.AddBook(env.books[0])
	err2 := env.lib.AddBook(emptyBook)
	err3 := env.lib.AddBook(env.books[0])

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err2 == nil {
		t.Errorf("book with empty data was added")
	}
	if err3 == nil {
		t.Errorf("duplicate book was added")
	}
	if len(env.lib.Books) != 1 {
		t.Errorf("book wasn't added")
	}
}

func TestLibrary_BorrowBook(t *testing.T) {
	env := newEnv()
	env.init()

	err := env.lib.BorrowBook("B1")
	err2 := env.lib.BorrowBook("IDoNotExist")
	err3 := env.lib.BorrowBook("B1")

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err2 == nil {
		t.Errorf("borrowed a non-existent book")
	}
	if err3 == nil {
		t.Errorf("borrowed an unavailable book")
	}
	if !env.lib.Books["B1"].IsBorrowed {
		t.Errorf("book wasn't borrowed")
	}
}

func TestLibrary_ReturnBook(t *testing.T) {
	env := newEnv()
	env.init()

	err := env.lib.ReturnBook("B2")
	err2 := env.lib.ReturnBook("IDoNotExist")
	err3 := env.lib.ReturnBook("B2")

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err2 == nil {
		t.Errorf("returned a non-existent book")
	}
	if err3 == nil {
		t.Errorf("returned an available book")
	}
	if env.lib.Books["B2"].IsBorrowed {
		t.Errorf("book wasn't returned")
	}
}

func TestLibrary_ListAvailableBooks(t *testing.T) {
	env := newEnv()
	env.init()

	availableBooks := env.lib.ListAvailableBooks()

	if !slices.Equal(availableBooks, env.books[0:1]) {
		t.Errorf("available books don't match")
	}
}
