package library

import (
	"errors"
	"time"
)

type book struct {
	Title   string
	Author  string
	Pages   int
	IsRead  bool
	AddTime time.Time
	ReadAt  *time.Time
}

func NewBook(title string, author string, pages int) *book {
	return &book{
		Title:   title,
		Author:  author,
		Pages:   pages,
		IsRead:  false,
		AddTime: time.Now(),
		ReadAt:  nil,
	}
}

type library struct {
	books map[string]book
}

func NewLibrary() *library {
	return &library{
		books: make(map[string]book),
	}
}

func (l *library) AddBook(book book) error {
	if _, ok := l.books[book.Title]; ok {
		return errors.New("book already exists")
	}

	l.books[book.Title] = book
	return nil

}

func (l *library) GetBook(title string) (book, error) {
	foundBook, ok := l.books[title]
	if !ok {
		return book{}, errors.New("book not found")
	}
	return foundBook, nil

}

func (l *library) MarkRead(title string) error {
	book, ok := l.books[title]
	if !ok {
		return errors.New("book not found")
	}
	book.IsRead = true
	return nil
}

func (l *library) DeleteBook(title string) error {
	_, ok := l.books[title]
	if !ok {
		return errors.New("task not found")
	}

	delete(l.books, title)

	return nil
}
