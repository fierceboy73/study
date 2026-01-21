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

	router.Path("/book").Methods("GET").HandlerFunc(s.httpHandlers.GetAllBooks)
	router.Path("/book").Methods("POST").HandlerFunc(s.httpHandlers.AddBook)
	router.Path("/book").Methods("GET").HandlerFunc(s.httpHandlers.GetBook)
	router.Path("/book/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.MarkRead)
	router.Path("/book/{title}").Methods("GET").HandlerFunc(s.httpHandlers.GetBook)
	router.Path("/book/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.DeleteBook)

	fmt.Println("Сервер запущен успешно на порту :9091")
	return http.ListenAndServe(":9091", router)

}
