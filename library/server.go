package library

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(HTTPHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: HTTPHandlers,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	// 1. Групповые операции (Список книг с фильтрами или без)
	// URL: /book ИЛИ /book?read=true ИЛИ /book?author=King
	router.HandleFunc("/book", s.httpHandlers.GetAllBooks).Methods("GET")
	router.HandleFunc("/book", s.httpHandlers.AddBook).Methods("POST")

	// 2. Операции с конкретной книгой
	// URL: /book/The%20Hobbit
	router.HandleFunc("/book/{title}", s.httpHandlers.GetBook).Methods("GET")
	router.HandleFunc("/book/{title}", s.httpHandlers.MarkRead).Methods("PATCH")
	router.HandleFunc("/book/{title}", s.httpHandlers.DeleteBook).Methods("DELETE")

	fmt.Println("Сервер запущен успешно на порту :9091")
	return http.ListenAndServe(":9091", router)
}
