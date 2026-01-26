package library

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrBookNotFound = errors.New("book not found")

type Book struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Author    string     `json:"author"`
	Pages     int        `json:"pages"`
	IsRead    bool       `json:"is_read"`
	CreatedAt time.Time  `json:"created_at"`
	ReadAt    *time.Time `json:"read_at"`
}

func NewBook(title string, author string, pages int) *Book {

	return &Book{
		Title:     title,
		Author:    author,
		Pages:     pages,
		IsRead:    false,
		CreatedAt: time.Time{},
		ReadAt:    nil,
	}

}

type Library struct {
	pool *pgxpool.Pool
}

func NewLibrary(pool *pgxpool.Pool) *Library {
	return &Library{
		pool: pool,
	}
}

func (l *Library) AddBook(ctx context.Context, b Book) (Book, error) {
	query := `
		INSERT INTO books (title, author, pages, is_read)
		VALUES ($1, $2, $3, false)
		RETURNING id, title, author, pages, is_read, created_at, read_at;
	`

	var created Book
	err := l.pool.QueryRow(ctx, query, b.Title, b.Author, b.Pages).Scan(
		&created.ID,
		&created.Title,
		&created.Author,
		&created.Pages,
		&created.IsRead,
		&created.CreatedAt,
		&created.ReadAt,
	)
	if err != nil {
		return Book{}, err
	}
	return created, nil
}

func (l *Library) GetBookByID(ctx context.Context, id int) (Book, error) {
	query := `SELECT id, title, author, pages, is_read, created_at, read_at FROM books WHERE id = $1`

	var b Book
	err := l.pool.QueryRow(ctx, query, id).Scan(
		&b.ID, &b.Title, &b.Author, &b.Pages, &b.IsRead, &b.CreatedAt, &b.ReadAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Book{}, ErrBookNotFound
		}
		return Book{}, err
	}
	return b, nil
}

func (l *Library) GetBookByTitle(ctx context.Context, title string) (Book, error) {
	query := `SELECT id, title, author, pages, is_read, created_at, read_at FROM books WHERE title = $1`

	var b Book
	err := l.pool.QueryRow(ctx, query, title).Scan(
		&b.ID, &b.Title, &b.Author, &b.Pages, &b.IsRead, &b.CreatedAt, &b.ReadAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Book{}, ErrBookNotFound
		}
		return Book{}, err
	}
	return b, nil
}

func (l *Library) MarkReadByID(ctx context.Context, id int) error {
	query := `UPDATE books SET is_read = true, read_at = $1 WHERE id = $2`

	res, err := l.pool.Exec(ctx, query, time.Now(), id)
	if err != nil {
		return err
	}

	// Проверяем, была ли вообще такая книга
	if res.RowsAffected() == 0 {
		return ErrBookNotFound
	}
	return nil
}

func (l *Library) MarkReadByTitle(ctx context.Context, title string) error {
	query := `UPDATE books SET is_read = true, read_at = $1 WHERE title = $2`

	res, err := l.pool.Exec(ctx, query, time.Now(), title)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return ErrBookNotFound
	}
	return nil
}

func (l *Library) DeleteBook(ctx context.Context, id int) error {
	query := `DELETE FROM books WHERE id = $1`

	res, err := l.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return ErrBookNotFound
	}
	return nil
}

func (l *Library) GetAllBooks(ctx context.Context, author string, isRead *bool) ([]Book, error) {
	base := `SELECT id, title, author, pages, is_read, created_at, read_at FROM books`

	var (
		rows pgx.Rows
		err  error
	)

	switch {
	case author != "" && isRead != nil:
		rows, err = l.pool.Query(ctx, base+` WHERE author = $1 AND is_read = $2 ORDER BY id`, author, *isRead)
	case author != "":
		rows, err = l.pool.Query(ctx, base+` WHERE author = $1 ORDER BY id`, author)
	case isRead != nil:
		rows, err = l.pool.Query(ctx, base+` WHERE is_read = $1 ORDER BY id`, *isRead)
	default:
		rows, err = l.pool.Query(ctx, base+` ORDER BY id`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close() // Обязательно закрываем rows!

	var result []Book

	// Итерируемся по результатам
	for rows.Next() {
		var b Book
		err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Pages, &b.IsRead, &b.CreatedAt, &b.ReadAt)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}

	// Проверяем, не возникло ли ошибок во время итерации
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
