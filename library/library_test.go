package library

import (
	"slices"
	"testing"
)

func newSeededLibrary(t *testing.T, books ...Book) *Library {
	t.Helper()
	lib := NewLibrary()
	for _, book := range books {
		if err := lib.AddBook(book); err != nil {
			t.Fatalf("setup AddBook(%q) failed: %v", book.ID, err)
		}
	}
	return lib
}

func TestLibrary_AddBook(t *testing.T) {
	tests := []struct {
		name    string
		book    Book
		wantErr bool
	}{
		{
			"valid add",
			Book{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false},
			false,
		},
		{
			"empty book",
			Book{ID: "\n", Title: "\r\n", Author: "   \n  \r\n", IsBorrowed: false},
			true,
		},
		{
			"duplicate book id",
			Book{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lib := newSeededLibrary(t,
				Book{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
			)
			if err := lib.AddBook(tt.book); (err != nil) != tt.wantErr {
				t.Errorf("AddBook(%+v) error = %v, wantErr: %v", tt.book, err, tt.wantErr)
			}
			if !tt.wantErr && len(lib.Books) != 2 {
				t.Errorf("got %d books, want 2", len(lib.Books))
			}
			if tt.wantErr && len(lib.Books) != 1 {
				t.Errorf("got %d books, want 1", len(lib.Books))
			}
		})
	}
}

func TestLibrary_BorrowBook(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid borrow", "B1", false},
		{"non-existent book", "IDoNotExist", true},
		{"already borrowed", "B2", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lib := newSeededLibrary(t,
				Book{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false},
				Book{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
			)
			if err := lib.BorrowBook(tt.id); (err != nil) != tt.wantErr {
				t.Errorf("BorrowBook(%q) error = %v, wantErr: %v", tt.id, err, tt.wantErr)
			}
			if !tt.wantErr && !lib.Books[tt.id].IsBorrowed {
				t.Errorf("BorrowBook(%q): IsBorrowed = false, want true", tt.id)
			}
		})
	}
}

func TestLibrary_ReturnBook(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{"valid return", "B2", false},
		{"non-existent book", "IDoNotExist", true},
		{"not borrowed", "B1", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lib := newSeededLibrary(t,
				Book{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false},
				Book{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
			)
			if err := lib.ReturnBook(tt.id); (err != nil) != tt.wantErr {
				t.Errorf("ReturnBook(%q) error = %v, wantErr %v", tt.id, err, tt.wantErr)
			}
			if !tt.wantErr && lib.Books[tt.id].IsBorrowed {
				t.Errorf("ReturnBook(%q): IsBorrowed = true, want false", tt.id)
			}
		})
	}
}

func TestLibrary_ListAvailableBooks(t *testing.T) {
	lib := newSeededLibrary(t,
		Book{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false},
		Book{ID: "B2", Title: "Goodbye, World", Author: "AM", IsBorrowed: true},
	)

	got := lib.ListAvailableBooks()
	want := []Book{{ID: "B1", Title: "The Sussy World", Author: "Sussus Amogus", IsBorrowed: false}}

	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
