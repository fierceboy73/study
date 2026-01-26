// package library

// import (
// 	"fmt"
// 	"sync"
// 	"testing"
// )

// func TestLibraryRaceConditions(t *testing.T) {
// 	lib := NewLibrary()

// 	// Добавляем несколько книг
// 	for i := 0; i < 10; i++ {
// 		book := NewBook(fmt.Sprintf("Book%d", i), "Author", 100+i)
// 		lib.AddBook(*book)
// 	}

// 	// Запускаем множество горутин
// 	var wg sync.WaitGroup
// 	for i := 0; i < 100; i++ {
// 		wg.Add(1)
// 		go func(id int) {
// 			defer wg.Done()

// 			// Разные горутины делают разные операции
// 			switch id % 4 {
// 			case 0:
// 				lib.GetBook("Book1")
// 			case 1:
// 				lib.MarkRead("Book2")
// 			case 2:
// 				lib.GetAllBooks() // ← БУДЕТ ГОНКА С ТЕКУЩЕЙ РЕАЛИЗАЦИЕЙ!
// 			case 3:
// 				book := NewBook(fmt.Sprintf("NewBook%d", id), "Author", 50)
// 				lib.AddBook(*book)
// 			}
// 		}(i)
// 	}

//		wg.Wait()
//	}
package library
