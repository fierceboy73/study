package main

import (
	simple_connection "library/feature_postgres"
	"library/library"
)

func main() {
	simple_connection.CheckConnection()
	lib := library.NewLibrary()
	handlers := library.NewHTTPHandlers(lib)
	server := library.NewHTTPServer(handlers)
	server.StartServer()

}
