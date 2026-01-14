package main

import "library/library"

func main() {
	lib := library.NewLibrary()
	handlers := library.NewHTTPHandlers(lib)
	server := library.NewHTTPServer(handlers)
	server.StartServer()

}
