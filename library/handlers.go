package library

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	library *library
}

func NewHTTPHandlers(library *library) *HTTPHandlers {
	return &HTTPHandlers{
		library: library,
	}
}

/*
pattern: /book
method: POST
info: JSON in http request body

succeed:
-201 STATUS CREATED
response body: JSON represents created book



failed:
status code: 400, 500, 409...
response body: error in JSON + time

*/

func (h *HTTPHandlers) AddBook(w http.ResponseWriter, r *http.Request) {
	var bookDTO BookDTO
	if err := json.NewDecoder(r.Body).Decode(&bookDTO); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := bookDTO.ValidateForCreate(); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	book := NewBook(bookDTO.Title, bookDTO.Author, bookDTO.Pages)
	if err := h.library.AddBook(*book); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response")
		return
	}

}

/*
pattern: /book/{title}
method:PATCH
info: pattern + JSON in request body (what to change)

succeed:
200 OK
response body: JSON with edited book

failed:
status code: 400, 409,404, 500...
respose body: error in JSON + time
*/
func (h *HTTPHandlers) MarkRead(w http.ResponseWriter, r *http.Request) {
	title, _ := mux.Vars(r)["title"]

	if err := h.library.MarkRead(title); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	book, err := h.library.GetBook(title)
	if err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusNotFound)
		return

	}
	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response")
		return
	}

}

/*
pattern: /book/{title}
method: GET
info: getting book in query params

succeed:
200 STATUS CODE
response body: JSON represents found book

failed:
STATUS CODE 400, 500, 404
response body: error JSON + time
*/
func (h *HTTPHandlers) GetBook(w http.ResponseWriter, r *http.Request) {
	title, _ := mux.Vars(r)["title"]

	if title == "" {
		allBooks := h.library.GetAllBooks()
		b, err := json.MarshalIndent(allBooks, "", "    ")
		if err != nil {
			panic(err)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(b); err != nil {
			fmt.Println("failed to write http response")
			return
		}
	}

	book, err := h.library.GetBook(title)
	if err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response")
		return
	}

}

/*
pattern: /book/?query
method: GET
info: getting all books with query filter

succeed:
200 STATUS CODE
response body: JSON represents found book

failed:
STATUS CODE 400, 500, 404
response body: error JSON + time
*/
func (h *HTTPHandlers) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	readQuery := query.Get("read")
	authorQuery := query.Get("author")
	if readQuery == "true" {
		readBooks := h.library.GetAllFilteredBooks(true)
		if readBooks == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, err := json.MarshalIndent(readBooks, "", "    ")
		if err != nil {
			panic(err)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(b); err != nil {
			fmt.Println("failed to write http response")
			return
		}
	} else {
		readBooks := h.library.GetAllFilteredBooks(false)
		if readBooks == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, err := json.MarshalIndent(readBooks, "", "    ")
		if err != nil {
			panic(err)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(b); err != nil {
			fmt.Println("failed to write http response")
			return
		}
	}

	if authorQuery != "" {
		filteredBooks := h.library.GetAllBooksByAuthor(authorQuery)
		if filteredBooks == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		b, err := json.MarshalIndent(filteredBooks, "", "    ")
		if err != nil {
			panic(err)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(b); err != nil {
			fmt.Println("failed to write http response")
			return
		}
	}

}

/*
pattern: /book/{title}
method: DELETE
info: pattern

succeed:
204 (?)
response body: -

failed:
status code: 404, 500, 400
response body: error in JSON + time
*/
func (h *HTTPHandlers) DeleteBook(w http.ResponseWriter, r *http.Request) {
	title, _ := mux.Vars(r)["title"]

	if err := h.library.DeleteBook(title); err != nil {
		errDTO := NewErrorDTO(err.Error())
		http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
