package library

import (
	"errors"
	"fmt"
	"strings"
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
	return &Library{
		Books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if strings.TrimSpace(b.ID) == "" ||
		strings.TrimSpace(b.Title) == "" ||
		strings.TrimSpace(b.Author) == "" {
		return errors.New("cannot add a book with empty data")
	}
	if _, exists := l.Books[b.ID]; exists {
		return fmt.Errorf("book with id '%s' already exists", b.ID)
	}

	l.Books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with id '%s' does not exist", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book '%s' is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[book.ID] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with id '%s' does not exist", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book '%s' isn't borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[book.ID] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}
