package library

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	library *Library
}

func NewHTTPHandlers(library *Library) *HTTPHandlers {
	return &HTTPHandlers{
		library: library,
	}
}

// POST /books (и legacy POST /book)
func (h *HTTPHandlers) AddBook(w http.ResponseWriter, r *http.Request) {
	var bookDTO BookDTO
	if err := json.NewDecoder(r.Body).Decode(&bookDTO); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := bookDTO.ValidateForCreate(); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Создаем объект книги (бизнес-логика)
	book := NewBook(bookDTO.Title, bookDTO.Author, bookDTO.Pages)

	// Передаем r.Context() для поддержки отмены запроса
	created, err := h.library.AddBook(r.Context(), *book)
	if err != nil {
		h.sendError(w, "Failed to save book: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

// GET /books/{id}
func (h *HTTPHandlers) GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "ID must be an integer", http.StatusBadRequest)
		return
	}

	book, err := h.library.GetBookByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(book)
}

// GET /book/{title} (legacy)
func (h *HTTPHandlers) GetBookByTitle(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	book, err := h.library.GetBookByTitle(r.Context(), title)
	if err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(book)
}

// PATCH /books/{id}/read
func (h *HTTPHandlers) MarkReadByID(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "ID must be an integer", http.StatusBadRequest)
		return
	}

	if err := h.library.MarkReadByID(r.Context(), id); err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	book, err := h.library.GetBookByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(book)
}

// PATCH /book/{title} (legacy)
func (h *HTTPHandlers) MarkReadByTitle(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	if err := h.library.MarkReadByTitle(r.Context(), title); err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	book, err := h.library.GetBookByTitle(r.Context(), title)
	if err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(book)
}

// GET /books?author=...&read=true (и legacy GET /book)
func (h *HTTPHandlers) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	author := query.Get("author")

	var isReadPtr *bool
	if readStr := query.Get("read"); readStr != "" {
		val, err := strconv.ParseBool(readStr)
		if err != nil {
			h.sendError(w, "read must be a boolean", http.StatusBadRequest)
			return
		}
		isReadPtr = &val
	}

	// Вся фильтрация теперь происходит в SQL
	result, err := h.library.GetAllBooks(r.Context(), author, isReadPtr)
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

// DELETE /books/{id} (и legacy DELETE /book/{id})
func (h *HTTPHandlers) DeleteBook(w http.ResponseWriter, r *http.Request) {
	// 1. Извлекаем параметры
	vars := mux.Vars(r)

	// 2. Конвертируем строку в число
	intID, err := strconv.Atoi(vars["id"])
	if err != nil {
		// Обязательно возвращаем ответ клиенту, иначе функция пойдет дальше!
		h.sendError(w, "ID must be an integer", http.StatusBadRequest)
		return
	}

	// 3. Вызываем метод библиотеки
	if err := h.library.DeleteBook(r.Context(), intID); err != nil {
		if errors.Is(err, ErrBookNotFound) {
			h.sendError(w, "Book not found", http.StatusNotFound)
			return
		}
		h.sendError(w, "Internal error", http.StatusInternalServerError)
		return
	}

	// 4. Успешный ответ (204 No Content)
	w.WriteHeader(http.StatusNoContent)
}

// Вспомогательный метод для отправки ошибок (уменьшает дублирование кода)
func (h *HTTPHandlers) sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	errDTO := NewErrorDTO(message)
	_ = json.NewEncoder(w).Encode(errDTO)
}
