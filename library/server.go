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

	// REST API (новое): /books
	router.HandleFunc("/books", s.httpHandlers.GetAllBooks).Methods("GET")
	router.HandleFunc("/books", s.httpHandlers.AddBook).Methods("POST")
	router.HandleFunc("/books/{id:[0-9]+}", s.httpHandlers.GetBookByID).Methods("GET")
	router.HandleFunc("/books/{id:[0-9]+}/read", s.httpHandlers.MarkReadByID).Methods("PATCH")
	router.HandleFunc("/books/{id:[0-9]+}", s.httpHandlers.DeleteBook).Methods("DELETE")

	// Legacy API (старое): /book
	router.HandleFunc("/book", s.httpHandlers.GetAllBooks).Methods("GET")
	router.HandleFunc("/book", s.httpHandlers.AddBook).Methods("POST")
	router.HandleFunc("/book/{id:[0-9]+}", s.httpHandlers.DeleteBook).Methods("DELETE")
	router.HandleFunc("/book/{title}", s.httpHandlers.GetBookByTitle).Methods("GET")
	router.HandleFunc("/book/{title}", s.httpHandlers.MarkReadByTitle).Methods("PATCH")

	fmt.Println("Сервер запущен успешно на порту :9091")
	return http.ListenAndServe(":9091", router)
}
