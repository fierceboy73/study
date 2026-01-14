package library

import (
	"errors"
	"sync"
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
	mtx   sync.RWMutex
	books map[string]book
}

func NewLibrary() *library {
	return &library{
		books: make(map[string]book),
	}
}

func (l *library) AddBook(b book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.books[b.Title]; ok {
		return errors.New("book already exists")
	}

	l.books[b.Title] = b
	return nil

}

func (l *library) GetBook(title string) (book, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	foundBook, ok := l.books[title]
	if !ok {
		return book{}, errors.New("book not found")
	}
	return foundBook, nil

}

func (l *library) GetAllBooks() map[string]book {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	return l.books

}

func (l *library) MarkRead(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.books[title]
	if !ok {
		return errors.New("book not found")
	}

	book.IsRead = true
	now := time.Now()
	book.ReadAt = &now

	l.books[title] = book

	return nil
}

func (l *library) DeleteBook(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	_, ok := l.books[title]
	if !ok {
		return errors.New("task not found")
	}

	delete(l.books, title)

	return nil
}
