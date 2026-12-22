package library

import (
	"errors"
	"fmt"
	"sort"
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
	return &Library{Books: make(map[string]Book)}
}

func (l *Library) AddBook(book Book) error {
	if book.ID == "" {
		return errors.New("book ID cannot be empty")
	}
	if _, exists := l.Books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}
	l.Books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %q is already borrowed", book.Title)
	}
	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book with ID %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %q was not borrowed", book.Title)
	}
	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	sort.Slice(available, func(i, j int) bool { return available[i].ID < available[j].ID })
	return available
}
